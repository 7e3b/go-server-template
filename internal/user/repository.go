package user

import (
	"context"
	"fmt"
)

type primary interface {
	create(context.Context, *User) error
	update(context.Context, *User) error
	readById(context.Context, string) (*User, error)
	readByUsername(context.Context, string) (*User, error)
	delete(context.Context, string) error
}

type cache interface {
	get(context.Context, string) (*User, error)
	set(context.Context, *User) error
}

type Repository struct {
	primary primary
	cache   cache
}

func NewRepository(primary primary, cache cache) *Repository {
	return &Repository{primary: primary, cache: cache}
}

func (r *Repository) readByUsername(ctx context.Context, username string) (*User, error) {
	user, err := r.primary.readByUsername(ctx, username)
	if err != nil {
		err = fmt.Errorf("primary.readByUsername: %w", err)
		return nil, err
	}
	return user, nil
}

func (r *Repository) update(ctx context.Context, user *User) error {
	if err := r.primary.update(ctx, user); err != nil {
		err = fmt.Errorf("primary.update: %w", err)
		return err
	}
	if err := r.cache.set(ctx, user); err != nil {
		err = fmt.Errorf("cache.set: %w", err)
		return err
	}
	return nil
}
