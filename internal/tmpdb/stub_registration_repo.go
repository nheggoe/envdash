package tmpdb

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"envdash/internal/model"
	"errors"
)

var ErrNotFound = errors.New("not found")

// inMemoryRegistrationRepo is a stub implementing RegistrationRepo (copied from the `registration_test`).
type inMemoryRegistrationRepo struct {
	data map[string]model.Registration
}

func NewInMemoryRegistrationRepo() *inMemoryRegistrationRepo {
	return &inMemoryRegistrationRepo{data: make(map[string]model.Registration)}
}

func (r *inMemoryRegistrationRepo) Create(_ context.Context, reg model.Registration) (string, error) {
	id, err := generateTestID()
	if err != nil {
		return "", err
	}
	reg.ID = id
	r.data[id] = reg
	return id, nil
}

func (r *inMemoryRegistrationRepo) Get(_ context.Context, id string) (model.Registration, error) {
	reg, ok := r.data[id]
	if !ok {
		return model.Registration{}, ErrNotFound
	}
	return reg, nil
}

func (r *inMemoryRegistrationRepo) GetAll(_ context.Context) ([]model.Registration, error) {
	regs := make([]model.Registration, 0, len(r.data))
	for _, reg := range r.data {
		regs = append(regs, reg)
	}
	return regs, nil
}

func (r *inMemoryRegistrationRepo) Update(_ context.Context, id string, reg model.Registration) error {
	if _, ok := r.data[id]; !ok {
		return ErrNotFound
	}
	reg.ID = id
	r.data[id] = reg
	return nil
}

func (r *inMemoryRegistrationRepo) Delete(_ context.Context, id string) error {
	if _, ok := r.data[id]; !ok {
		return ErrNotFound
	}
	delete(r.data, id)
	return nil
}

func generateTestID() (string, error) {
	b := make([]byte, 8) //nolint:mnd
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
