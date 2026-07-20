package user

import (
	"github.com/OmarLP/gocourse_domain/domain"
	"log"
)

type (
	// campos por los cuales se puede filtrar al obtener los usuarios
	Filters struct {
		FirstName string
		LastName  string
	}

	// definir como crear un usuario cuando se le pase los datos como string y así para cada método que se quiera implementar en el service
	Service interface {
		Create(firstName, lastName, email, phone string) (*domain.User, error)
		GetAll(filters Filters, offset, limit int64) ([]domain.User, error)
		Get(id string) (*domain.User, error)
		Delete(id string) error
		Update(id string, firstName *string, lastName *string, email *string, phone *string) error
		Count(filters Filters) (int64, error)
	}

	// implementa la interface
	service struct {
		log  *log.Logger
		repo Repository
	}
)

// Constructor que devuelve esa implementación del service y recibe como argumento la interface del repository para tener acceso a los métodos de la capa de persistencia
func NewService(log *log.Logger, repo Repository) Service {
	return &service{
		log:  log,
		repo: repo,
	}
}

// método para guardar el usuario en la base de datos, con receptor que es service
func (s service) Create(firstName, lastName, email, phone string) (*domain.User, error) {
	s.log.Println("Create user service")
	user := domain.User{
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Phone:     phone,
	}

	if err := s.repo.Create(&user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (s service) GetAll(filters Filters, offset, limit int64) ([]domain.User, error) {
	users, err := s.repo.GetAll(filters, offset, limit)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (s service) Get(id string) (*domain.User, error) {
	user, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s service) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s service) Update(id string, firstName *string, lastName *string, email *string, phone *string) error {
	return s.repo.Update(id, firstName, lastName, email, phone)
}

func (s service) Count(filters Filters) (int64, error) {
	return s.repo.Count(filters)
}
