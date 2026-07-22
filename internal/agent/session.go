package agent

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	sessionRecordVersion = 1
	maxSessionFileSize   = 64 << 20
)

type session struct {
	mu       sync.Mutex
	messages []Message
}

type persistedTurn struct {
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	Messages  []Message `json:"messages"`
}

// sessionStore keeps hot sessions in memory and, when directory is non-empty,
// appends each completed turn to a crash-tolerant JSONL file.
type sessionStore struct {
	mu         sync.RWMutex
	sessions   map[string]*session
	directory  string
	maxHistory int
}

func newSessionStore(directory string, maxHistory int) *sessionStore {
	return &sessionStore{
		sessions:   make(map[string]*session),
		directory:  strings.TrimSpace(directory),
		maxHistory: maxHistory,
	}
}

// acquire holds a store read lock for the complete turn. This lets independent
// sessions run concurrently while reset waits for an active turn to finish.
func (s *sessionStore) acquire(id string) (*session, func(), error) {
	for {
		s.mu.RLock()
		item := s.sessions[id]
		if item != nil {
			item.mu.Lock()
			return item, func() {
				item.mu.Unlock()
				s.mu.RUnlock()
			}, nil
		}
		s.mu.RUnlock()

		s.mu.Lock()
		if s.sessions[id] == nil {
			messages, err := s.load(id)
			if err != nil {
				s.mu.Unlock()
				return nil, nil, err
			}
			s.sessions[id] = &session{messages: messages}
		}
		s.mu.Unlock()
	}
}

func (s *sessionStore) appendTurn(id string, messages []Message) error {
	if !s.persistent() || len(messages) == 0 {
		return nil
	}
	if err := os.MkdirAll(s.directory, 0o700); err != nil {
		return fmt.Errorf("create session directory: %w", err)
	}
	if err := os.Chmod(s.directory, 0o700); err != nil {
		return fmt.Errorf("secure session directory: %w", err)
	}
	record := persistedTurn{
		Version:   sessionRecordVersion,
		CreatedAt: time.Now().UTC(),
		Messages:  scrubMessages(messages),
	}
	data, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("encode session turn: %w", err)
	}
	data = append(data, '\n')
	file, err := os.OpenFile(s.path(id), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("open session file: %w", err)
	}
	closeWith := func(primary error) error {
		if closeErr := file.Close(); closeErr != nil {
			return errors.Join(primary, fmt.Errorf("close session file: %w", closeErr))
		}
		return primary
	}
	if err := file.Chmod(0o600); err != nil {
		return closeWith(fmt.Errorf("secure session file: %w", err))
	}
	info, err := file.Stat()
	if err != nil {
		return closeWith(fmt.Errorf("inspect session file before append: %w", err))
	}
	if info.Size()+int64(len(data)) > maxSessionFileSize {
		return closeWith(fmt.Errorf("session file would exceed %d MiB safety limit; reset this session to continue", maxSessionFileSize>>20))
	}
	rollbackWith := func(primary error) error {
		if truncateErr := file.Truncate(info.Size()); truncateErr != nil {
			primary = errors.Join(primary, fmt.Errorf("roll back incomplete session turn: %w", truncateErr))
		} else if syncErr := file.Sync(); syncErr != nil {
			primary = errors.Join(primary, fmt.Errorf("sync rolled-back session file: %w", syncErr))
		}
		return closeWith(primary)
	}
	if _, err := file.Write(data); err != nil {
		return rollbackWith(fmt.Errorf("append session turn: %w", err))
	}
	if err := file.Sync(); err != nil {
		return rollbackWith(fmt.Errorf("sync session turn: %w", err))
	}
	return closeWith(nil)
}

func (s *sessionStore) load(id string) ([]Message, error) {
	if !s.persistent() {
		return nil, nil
	}
	directoryExists, err := s.directoryExists()
	if err != nil {
		return nil, err
	}
	if !directoryExists {
		return nil, nil
	}
	path := s.path(id)
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("inspect session file: %w", err)
	}
	if info.Size() > maxSessionFileSize {
		return nil, fmt.Errorf("session file exceeds %d MiB safety limit", maxSessionFileSize>>20)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read session file: %w", err)
	}
	if len(data) == 0 {
		return nil, nil
	}

	terminated := bytes.HasSuffix(data, []byte{'\n'})
	lines := bytes.Split(data, []byte{'\n'})
	if terminated {
		lines = lines[:len(lines)-1]
	}
	messages := make([]Message, 0, len(lines)*2)
	repairedPartialTail := false
	for index, line := range lines {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var record persistedTurn
		if err := json.Unmarshal(line, &record); err != nil {
			if index == len(lines)-1 && !terminated {
				// A process can stop between writing the JSON body and its newline.
				// Remove only that incomplete tail so a future append starts cleanly;
				// corruption in committed lines is fatal.
				validEnd := bytes.LastIndexByte(data, '\n') + 1
				if err := os.Truncate(path, int64(validEnd)); err != nil {
					return nil, fmt.Errorf("repair incomplete session tail: %w", err)
				}
				repairedPartialTail = true
				break
			}
			return nil, fmt.Errorf("decode session record %d: %w", index+1, err)
		}
		if record.Version != sessionRecordVersion {
			return nil, fmt.Errorf("unsupported session record version %d", record.Version)
		}
		messages = append(messages, scrubMessages(record.Messages)...)
	}
	if !terminated && !repairedPartialTail {
		// A complete JSON value without its delimiter is valid recoverable data,
		// but it needs a newline before the next append.
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return nil, fmt.Errorf("open session tail for repair: %w", err)
		}
		if _, err := file.Write([]byte{'\n'}); err != nil {
			_ = file.Close()
			return nil, fmt.Errorf("repair session delimiter: %w", err)
		}
		if err := file.Sync(); err != nil {
			_ = file.Close()
			return nil, fmt.Errorf("sync repaired session delimiter: %w", err)
		}
		if err := file.Close(); err != nil {
			return nil, fmt.Errorf("close repaired session file: %w", err)
		}
	}
	return trimHistory(messages, s.maxHistory), nil
}

func (s *sessionStore) reset(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.persistent() {
		directoryExists, err := s.directoryExists()
		if err != nil {
			return err
		}
		if directoryExists {
			if err := os.Remove(s.path(id)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("remove session file: %w", err)
			}
		}
	}
	delete(s.sessions, id)
	return nil
}

func (s *sessionStore) resetAll() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.persistent() {
		directoryExists, err := s.directoryExists()
		if err != nil {
			return err
		}
		var entries []os.DirEntry
		if directoryExists {
			entries, err = os.ReadDir(s.directory)
		}
		if err != nil {
			return fmt.Errorf("read session directory: %w", err)
		}
		var removeErrors []error
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasPrefix(entry.Name(), "session-") || filepath.Ext(entry.Name()) != ".jsonl" {
				continue
			}
			if err := os.Remove(filepath.Join(s.directory, entry.Name())); err != nil && !errors.Is(err, fs.ErrNotExist) {
				removeErrors = append(removeErrors, fmt.Errorf("remove %s: %w", entry.Name(), err))
			}
		}
		if len(removeErrors) > 0 {
			return errors.Join(removeErrors...)
		}
	}
	s.sessions = make(map[string]*session)
	return nil
}

func (s *sessionStore) count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.sessions)
}

func (s *sessionStore) persistent() bool { return s.directory != "" }

func (s *sessionStore) directoryExists() (bool, error) {
	info, err := os.Stat(s.directory)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect session directory: %w", err)
	}
	if !info.IsDir() {
		return false, fmt.Errorf("session path is not a directory: %s", s.directory)
	}
	return true, nil
}

func (s *sessionStore) path(id string) string {
	digest := sha256.Sum256([]byte(id))
	return filepath.Join(s.directory, "session-"+hex.EncodeToString(digest[:])+".jsonl")
}
