package user

import (
	"context"
	"fmt"
)

type primary interface {
	setup(context.Context) error
	create(context.Context, *User) error
	update(context.Context, *User) error
	readById(context.Context, string) (*User, error)
	readByUsername(context.Context, string) (*User, error)
	delete(context.Context, string) error
}

type cache interface {
	setup(context.Context) error
	get(context.Context, string) (*User, error)
	set(context.Context, *User) error
}

type Repository struct {
	primary primary
	cache   cache
}

func NewRepository(ctx context.Context, primary primary, cache cache) (*Repository, error) {
	r := &Repository{primary: primary, cache: cache}
	if err := r.setup(ctx); err != nil {
		err = fmt.Errorf("setup: %w", err)
		return nil, err
	}
	return r, nil
}

func (r *Repository) setup(ctx context.Context) error {
	if err := r.primary.setup(ctx); err != nil {
		err = fmt.Errorf("primary.setup: %w", err)
		return err
	}
	if err := r.cache.setup(ctx); err != nil {
		err = fmt.Errorf("cache.setup: %w", err)
		return err
	}
	return nil
}

func (r *Repository) readByUsername(ctx context.Context, username string) (*User, error) {
	user, err := r.primary.readByUsername(ctx, username)
	if err != nil {
		err = fmt.Errorf("primary.readByUsername: %w", err)
		return nil, err
	}
	return user, nil
}
