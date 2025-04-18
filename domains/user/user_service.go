package user

type UserApiInterface[T any] interface {
	Create(data T) (any, error)
	Delete(id string) (any, error)
	GetOne(id string) (T, error)
	List() ([]T, error)
	Update(id string, data T) (any, error)
}

type UserService struct {
	api UserApiInterface[User]
}

func (s *UserService) Get() ([]User, error) {
	return s.api.List()
}

func (s *UserService) GetOne(id string) (User, error) {
	return s.api.GetOne(id)
}
