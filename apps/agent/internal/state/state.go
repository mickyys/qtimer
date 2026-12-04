package state

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

// FileStatus defines the processing status of a file.
type FileStatus string

const (
	// StatusPending means the file is new or modified and waiting to be processed.
	StatusPending FileStatus = "Pending"
	// StatusProcessing means the file is currently being processed.
	StatusProcessing FileStatus = "Processing"
	// StatusFailed means the file processing failed after all retries.
	StatusFailed FileStatus = "Failed"
	// StatusCompleted means the file was successfully processed and moved.
	StatusCompleted FileStatus = "Completed"
)

// FileState represents the state of a single file.
// file_name, file_size and processed_at were added in Task 04 for the UI
// (Dashboard/Actividad). They are optional: a state.json written before this
// task still loads, leaving the missing fields at their zero value.
type FileState struct {
	Hash        string     `json:"hash"`
	FileName    string     `json:"file_name,omitempty"`
	FileSize    int64      `json:"file_size,omitempty"`
	LastUpdate  time.Time  `json:"last_update"`
	ProcessedAt time.Time  `json:"processed_at,omitempty"`
	Status      FileStatus `json:"status"`
	RetryCount  int        `json:"retry_count"`
	Error       string     `json:"error,omitempty"`
}

// State represents the overall state of the agent.
type State struct {
	Files map[string]FileState `json:"files"`
	// LastSync records when the last scan/processing cycle finished.
	LastSync time.Time `json:"last_sync,omitempty"`
	// SentRows guarda, por nombre de archivo, el hash de cada fila ya subida en
	// modo incremental (clave CHIP|DORSAL). Es independiente de Files porque el
	// archivo se mueve a completados y se vuelve a exportar con el mismo nombre.
	SentRows map[string]map[string]string `json:"sent_rows,omitempty"`
	mu       sync.Mutex
}

// NewState creates a new State object.
func NewState() *State {
	return &State{
		Files: make(map[string]FileState),
	}
}

// LoadState loads the state from a JSON file.
func LoadState(path string) (*State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewState(), nil
		}
		return nil, err
	}

	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	// Make sure the map is initialized
	if s.Files == nil {
		s.Files = make(map[string]FileState)
	}

	return &s, nil
}

// SaveState saves the state to a JSON file.
func (s *State) SaveState(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// GetFileState returns the state of a file.
func (s *State) GetFileState(filepath string) (FileState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.Files[filepath]
	return state, ok
}

// GetFileStatesCopy returns a copy of the file states map.
func (s *State) GetFileStatesCopy() map[string]FileState {
	s.mu.Lock()
	defer s.mu.Unlock()

	copied := make(map[string]FileState)
	for key, value := range s.Files {
		copied[key] = value
	}
	return copied
}

// SetFileState sets the state of a file.
func (s *State) SetFileState(filepath string, state FileState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Files[filepath] = state
}

// GetFilesByStatus returns a map of file paths that match the given status.
func (s *State) GetFilesByStatus(status FileStatus) map[string]FileState {
	s.mu.Lock()
	defer s.mu.Unlock()

	files := make(map[string]FileState)
	for path, fileState := range s.Files {
		if fileState.Status == status {
			files[path] = fileState
		}
	}
	return files
}

// UpdateFileStatus updates the status of a file, along with an optional error message.
func (s *State) UpdateFileStatus(filepath string, status FileStatus, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if fileState, ok := s.Files[filepath]; ok {
		fileState.Status = status
		fileState.LastUpdate = time.Now().UTC()
		if err != nil {
			fileState.Error = err.Error()
		} else {
			fileState.Error = "" // Clear error on success
		}
		s.Files[filepath] = fileState
	}
}

// SetProcessedAt records when a file reached a terminal state (Completed/Failed).
func (s *State) SetProcessedAt(filepath string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if fileState, ok := s.Files[filepath]; ok {
		fileState.ProcessedAt = time.Now().UTC()
		s.Files[filepath] = fileState
	}
}

// SetLastSync records when the last scan/processing cycle finished.
func (s *State) SetLastSync() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LastSync = time.Now().UTC()
}

// GetLastSync returns when the last scan/processing cycle finished.
func (s *State) GetLastSync() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.LastSync
}

// GetSentRows devuelve una copia de las filas ya subidas de un archivo (clave → hash).
func (s *State) GetSentRows(fileName string) map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()

	copied := make(map[string]string, len(s.SentRows[fileName]))
	for k, v := range s.SentRows[fileName] {
		copied[k] = v
	}
	return copied
}

// MarkRowsSent registra filas confirmadas por el servidor (clave → hash).
func (s *State) MarkRowsSent(fileName string, rows map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.SentRows == nil {
		s.SentRows = make(map[string]map[string]string)
	}
	if s.SentRows[fileName] == nil {
		s.SentRows[fileName] = make(map[string]string, len(rows))
	}
	for k, v := range rows {
		s.SentRows[fileName][k] = v
	}
}

// RequeueProcessingFiles changes the status of any 'Processing' files back to 'Pending'.
// This is useful for handling agent restarts.
func (s *State) RequeueProcessingFiles() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	requeuedCount := 0
	for path, fileState := range s.Files {
		if fileState.Status == StatusProcessing {
			fileState.Status = StatusPending
			s.Files[path] = fileState
			requeuedCount++
		}
	}
	return requeuedCount
}

// IncrementRetryCount increments the retry counter for a file.
func (s *State) IncrementRetryCount(filepath string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if fileState, ok := s.Files[filepath]; ok {
		fileState.RetryCount++
		s.Files[filepath] = fileState
	}
}
