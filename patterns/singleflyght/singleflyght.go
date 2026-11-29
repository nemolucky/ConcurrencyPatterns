package main

import "golang.org/x/sync/singleflight"

type User struct {
	ID   string
	Name string
}

type Repository interface {
	GetUser(id string) (*User, error)
}

type UserService struct {
	loads singleflight.Group
	repo  Repository
}

func (u *UserService) GetUser(id string) (*User, error) {
	value, err, _ := u.loads.Do("user:"+id, func() (any, error) {
		return u.repo.GetUser(id)
	})

	if err != nil {
		return nil, err
	}

	return value.(*User), nil
}
