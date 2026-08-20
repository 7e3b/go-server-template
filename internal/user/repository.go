package user

import (
	"context"
	"fmt"

	"github.com/7e3b/go-otx"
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

func (r *Repository) readById(ctx context.Context, id string) (*User, error) {
	log := otx.Start(ctx)
	defer log.End()
	user, err := r.primary.readById(log.Ctx(), id)
	if err != nil {
		err = fmt.Errorf("r.primary.readById: %w", err)
		log.Error(err)
		return nil, err
	}
	return user, nil
}

func (r *Repository) readByUsername(ctx context.Context, username string) (*User, error) {
	log := otx.Start(ctx)
	defer log.End()
	user, err := r.primary.readByUsername(log.Ctx(), username)
	if err != nil {
		err = fmt.Errorf("r.primary.readByUsername: %w", err)
		log.Error(err)
		return nil, err
	}
	return user, nil
}

func (r *Repository) update(ctx context.Context, user *User) error {
	log := otx.Start(ctx)
	defer log.End()
	if err := r.primary.update(log.Ctx(), user); err != nil {
		err = fmt.Errorf("r.primary.update: %w", err)
		log.Error(err)
		return err
	}
	if err := r.cache.set(log.Ctx(), user); err != nil {
		err = fmt.Errorf("r.cache.set: %w", err)
		log.Error(err)
		return err
	}
	return nil
}
