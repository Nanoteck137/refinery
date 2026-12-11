package service

import (
	"log/slog"
	"os"
	"path"
)

var filesystemErr = NewServiceErrCreator("filesystem")

// DataDir is the persistent state directory for refinery.
type DataDir string

func (d DataDir) String() string {
	return string(d)
}

func (d DataDir) DatabaseFile() string {
	return path.Join(d.String(), "data.db")
}

func (d DataDir) Work() string {
	return path.Join(d.String(), "builds")
}

// FilesystemService owns the persistent data-directory layout.
type FilesystemService struct {
	logger  *slog.Logger
	dataDir DataDir
}

func NewFilesystemService(
	logger *slog.Logger,
	dataDir string,
) *FilesystemService {
	return &FilesystemService{
		logger:  logger,
		dataDir: DataDir(dataDir),
	}
}

func (s *FilesystemService) DataDir() DataDir {
	return s.dataDir
}

func (s *FilesystemService) DatabaseFile() string {
	return s.dataDir.DatabaseFile()
}

func (s *FilesystemService) WorkDir() string {
	return s.dataDir.Work()
}

func (s *FilesystemService) EnsureBaseDirs() error {
	dirs := []string{
		s.dataDir.String(),
		s.dataDir.Work(),
	}

	for _, dir := range dirs {
		err := os.MkdirAll(dir, 0o755)
		if err != nil {
			return filesystemErr.Wrap("create "+dir, err)
		}
	}

	return nil
}
