package service

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"knova/backend/modules/workspace/internal/model"
)

const (
	defaultListLimit = 20
	maxListLimit     = 500
)

type Service struct {
	repository Repository
	cache      Cache
	ids        IDGenerator
}

func New(repository Repository, cache Cache, ids IDGenerator) *Service {
	return &Service{repository: repository, cache: cache, ids: ids}
}

func normalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 128 || strings.ContainsRune(name, 0) {
		return "", model.ErrInvalidName
	}
	return name, nil
}

func (s *Service) Create(ctx context.Context, name string) (model.Workspace, error) {
	name, err := normalizeName(name)
	if err != nil {
		return model.Workspace{}, err
	}
	id, err := s.ids.NewID()
	if err != nil {
		return model.Workspace{}, fmt.Errorf("generate workspace ID: %w", err)
	}
	now := time.Now().UTC()
	return s.repository.Create(ctx, model.Workspace{
		WorkspaceID: id, Name: name, Status: model.StatusActive, CreatedAt: now, UpdatedAt: now,
	})
}

func (s *Service) Get(ctx context.Context, id string) (model.Workspace, error) {
	if w, ok := s.cache.Get(ctx, id); ok {
		return w, nil
	}
	return s.repository.Load(ctx, id, func(w model.Workspace) {
		s.cache.Set(ctx, w)
	})
}

func (s *Service) List(ctx context.Context, options ListOptions) ([]model.Workspace, error) {
	if options.Limit < 0 || options.Limit > maxListLimit || options.Offset < 0 ||
		(options.Status != "" && options.Status != model.StatusActive && options.Status != model.StatusArchived) {
		return nil, model.ErrInvalidList
	}
	if options.Limit == 0 {
		options.Limit = defaultListLimit
	}
	return s.repository.List(ctx, options)
}

func (s *Service) Rename(ctx context.Context, id, name string) (model.Workspace, error) {
	name, err := normalizeName(name)
	if err != nil {
		return model.Workspace{}, err
	}
	return s.update(ctx, id, func(w *model.Workspace) error {
		if w.Status == model.StatusArchived {
			return model.ErrWorkspaceArchived
		}
		w.Name = name
		return nil
	})
}

func (s *Service) UpdateProfile(ctx context.Context, id string, patch model.ProfilePatch) (model.Workspace, error) {
	return s.update(ctx, id, func(w *model.Workspace) error {
		if w.Status == model.StatusArchived {
			return model.ErrWorkspaceArchived
		}
		w.Profile.Apply(patch)
		return nil
	})
}

func (s *Service) Archive(ctx context.Context, id string) (model.Workspace, error) {
	return s.setStatus(ctx, id, model.StatusArchived)
}

func (s *Service) Restore(ctx context.Context, id string) (model.Workspace, error) {
	return s.setStatus(ctx, id, model.StatusActive)
}

func (s *Service) setStatus(ctx context.Context, id string, status model.Status) (model.Workspace, error) {
	return s.update(ctx, id, func(w *model.Workspace) error {
		w.Status = status
		return nil
	})
}

func (s *Service) update(ctx context.Context, id string, change func(*model.Workspace) error) (model.Workspace, error) {
	w, err := s.repository.Update(ctx, id, change)
	if err != nil {
		return model.Workspace{}, err
	}
	s.cache.Delete(ctx, id)
	return w, nil
}
