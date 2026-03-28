package usecase

import (
	"golang-clean/internal/entity"
	gateway "golang-clean/internal/gateway/messaging"
	"golang-clean/internal/model"
	"golang-clean/internal/model/converter"
	"golang-clean/internal/repository"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserUseCase struct {
	DB             *gorm.DB
	Log            *logrus.Logger
	Validate       *validator.Validate
	UserRepository *repository.UserRepository
	UserProducer   *gateway.UserProducer
}

func NewUserUseCase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate,
	userRepository *repository.UserRepository, userProducer *gateway.UserProducer) *UserUseCase {
	return &UserUseCase{
		DB:             db,
		Log:            log,
		Validate:       validate,
		UserRepository: userRepository,
		UserProducer:   userProducer,
	}
}

func (u *UserUseCase) Register(request *model.RegisterUserRequest) (*model.UserResponse, error) {
	tx := u.DB.Begin()
	defer tx.Rollback()

	request.ID = uuid.New().String()

	if err := u.Validate.Struct(request); err != nil {
		u.Log.WithError(err).Error("failed to validate request")
		return nil, fiber.ErrBadRequest
	}

	// Check if email already exists
	existingUser := new(entity.User)
	if err := u.UserRepository.FindByEmail(tx, existingUser, request.Email); err == nil {
		u.Log.Warn("email already registered")
		return nil, fiber.ErrConflict
	}

	password, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		u.Log.WithError(err).Error("failed to hash password")
		return nil, fiber.ErrInternalServerError
	}

	user := &entity.User{
		ID:       request.ID,
		Name:     request.Name,
		Email:    request.Email,
		Password: string(password),
		Token:    uuid.New().String(),
	}

	if err := u.UserRepository.Create(tx, user); err != nil {
		u.Log.WithError(err).Error("failed to create user")
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithError(err).Error("failed to commit transaction")
		return nil, fiber.ErrInternalServerError
	}

	event := converter.UserToEvent(user)
	if err := u.UserProducer.Send(event); err != nil {
		u.Log.WithError(err).Error("failed to send user event")
	}

	return converter.UserToResponse(user), nil
}

func (u *UserUseCase) Login(request *model.LoginUserRequest) (*model.UserResponse, error) {
	tx := u.DB.Begin()
	defer tx.Rollback()

	if err := u.Validate.Struct(request); err != nil {
		u.Log.WithError(err).Error("failed to validate request")
		return nil, fiber.ErrBadRequest
	}

	user := new(entity.User)
	if err := u.UserRepository.FindByEmail(tx, user, request.Email); err != nil {
		u.Log.WithError(err).Error("user not found")
		return nil, fiber.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		u.Log.WithError(err).Error("wrong password")
		return nil, fiber.ErrUnauthorized
	}

	user.Token = uuid.New().String()
	if err := u.UserRepository.Update(tx, user); err != nil {
		u.Log.WithError(err).Error("failed to update user token")
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithError(err).Error("failed to commit transaction")
		return nil, fiber.ErrInternalServerError
	}

	return converter.UserToResponse(user), nil
}

func (u *UserUseCase) Logout(request *model.LogoutUserRequest) error {
	tx := u.DB.Begin()
	defer tx.Rollback()

	if err := u.Validate.Struct(request); err != nil {
		u.Log.WithError(err).Error("failed to validate request")
		return fiber.ErrBadRequest
	}

	user := new(entity.User)
	if err := u.UserRepository.FindById(tx, user, request.ID); err != nil {
		u.Log.WithError(err).Error("user not found")
		return fiber.ErrNotFound
	}

	user.Token = ""
	if err := u.UserRepository.Update(tx, user); err != nil {
		u.Log.WithError(err).Error("failed to update user")
		return fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithError(err).Error("failed to commit transaction")
		return fiber.ErrInternalServerError
	}

	return nil
}

func (u *UserUseCase) Verify(request *model.VerifyUserRequest) (*model.Auth, error) {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.WithError(err).Error("failed to validate request")
		return nil, fiber.ErrUnauthorized
	}

	user := new(entity.User)
	if err := u.UserRepository.FindByToken(u.DB, user, request.Token); err != nil {
		u.Log.WithError(err).Error("user not found by token")
		return nil, fiber.ErrUnauthorized
	}

	return &model.Auth{
		ID:    user.ID,
		Email: user.Email,
	}, nil
}

func (u *UserUseCase) GetCurrent(auth *model.Auth) (*model.UserResponse, error) {
	user := new(entity.User)
	if err := u.UserRepository.FindById(u.DB, user, auth.ID); err != nil {
		u.Log.WithError(err).Error("user not found")
		return nil, fiber.ErrNotFound
	}

	return converter.UserToResponse(user), nil
}

func (u *UserUseCase) Update(request *model.UpdateUserRequest) (*model.UserResponse, error) {
	tx := u.DB.Begin()
	defer tx.Rollback()

	if err := u.Validate.Struct(request); err != nil {
		u.Log.WithError(err).Error("failed to validate request")
		return nil, fiber.ErrBadRequest
	}

	user := new(entity.User)
	if err := u.UserRepository.FindById(tx, user, request.ID); err != nil {
		u.Log.WithError(err).Error("user not found")
		return nil, fiber.ErrNotFound
	}

	if request.Name != "" {
		user.Name = request.Name
	}
	if request.Email != "" {
		user.Email = request.Email
	}
	if request.Password != "" {
		password, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
		if err != nil {
			u.Log.WithError(err).Error("failed to hash password")
			return nil, fiber.ErrInternalServerError
		}
		user.Password = string(password)
	}

	if err := u.UserRepository.Update(tx, user); err != nil {
		u.Log.WithError(err).Error("failed to update user")
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithError(err).Error("failed to commit transaction")
		return nil, fiber.ErrInternalServerError
	}

	return converter.UserToResponse(user), nil
}
