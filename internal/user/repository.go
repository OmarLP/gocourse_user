package user

import (
	"fmt"
	"github.com/OmarLP/gocourse_domain/domain"
	"log"
	"strings"

	"gorm.io/gorm"
)

// interface que define los métodos para interactuar con el modelo de usuario, en este caso solo Create
type Repository interface {
	Create(uer *domain.User) error
	GetAll(filters Filters, offset, limit int64) ([]domain.User, error)
	Get(id string) (*domain.User, error)
	Delete(id string) error
	Update(id string, firstName *string, lastName *string, email *string, phone *string) error
	Count(filters Filters) (int64, error)
}

// implementación de la interface Repository, con un campo db que es un puntero a gorm.DB para interactuar con la base de datos
type repo struct {
	log *log.Logger
	db  *gorm.DB
}

// constructor que recibe un puntero a gorm.DB y devuelve una instancia de repository con esa conexión a la base de datos
func NewRepository(log *log.Logger, db *gorm.DB) Repository {
	return &repo{
		log: log,
		db:  db,
	}
}

// método para crear un usuario en la base de datos, con receptor que es repository
func (repo *repo) Create(user *domain.User) error {
	// usar el método Create de gorm para insertar el usuario en la tabla correspondiente, pasando el puntero al usuario como argumento
	// crear el id del usuario
	// user.ID = uuid.New().String()

	if err := repo.db.Create(user).Error; err != nil {
		repo.log.Println(err)
		return err
	}

	repo.log.Println("user created with ID:", user.ID)
	return nil
}

func (repo *repo) GetAll(filters Filters, offset, limit int64) ([]domain.User, error) {
	var u []domain.User

	tx := repo.db.Model(&u)
	tx = applyFilters(tx, filters)
	tx = tx.Limit(int(limit)).Offset(int(offset))
	result := tx.Order("Created_at").Find(&u)
	if result.Error != nil {
		return nil, result.Error
	}

	/*
		if err := repo.db.Model(&u).Order("created_at desc").Find(&u).Error; err != nil {
			return nil, err
		}
	*/
	return u, nil
}

func (repo *repo) Get(id string) (*domain.User, error) {
	user := domain.User{ID: id}

	if err := repo.db.First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (repo *repo) Delete(id string) error {
	user := domain.User{ID: id}

	if err := repo.db.Delete(&user).Error; err != nil {
		return err
	}

	return nil
}

func (repo *repo) Update(id string, firstName *string, lastName *string, email *string, phone *string) error {
	values := make(map[string]interface{})

	if firstName != nil {
		values["first_name"] = *firstName
	}

	if lastName != nil {
		values["last_name"] = *lastName
	}

	if email != nil {
		values["email"] = *email
	}

	if phone != nil {
		values["phone"] = *phone
	}

	// id = ? es un placeholder para evitar inyecciones SQL, y values es el mapa con los campos a actualizar
	if err := repo.db.Model(&domain.User{}).Where("id = ?", id).Updates(values).Error; err != nil {
		return err
	}

	return nil
}

func applyFilters(tx *gorm.DB, filters Filters) *gorm.DB {
	if filters.FirstName != "" {
		filters.FirstName = fmt.Sprintf("%%%s%%", strings.ToLower(filters.FirstName))
		tx = tx.Where("lower(first_name) like ?", filters.FirstName)
	}

	if filters.LastName != "" {
		filters.LastName = fmt.Sprintf("%%%s%%", strings.ToLower(filters.LastName))
		tx = tx.Where("lower(last_name) like ?", filters.LastName)
	}

	return tx
}

func (repo *repo) Count(filters Filters) (int64, error) {
	var count int64

	tx := repo.db.Model(&domain.User{})
	tx = applyFilters(tx, filters)
	if err := tx.Count(&count).Error; err != nil {
		return 0, err
	}

	return int64(count), nil
}
