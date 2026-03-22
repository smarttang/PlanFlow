package user

import (
	"planflow/config"

	"gorm.io/gorm"
)

func GetByEmail(email string) (*User, error) {
	var u User
	err := config.DB.Where("email = ?", email).First(&u).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func GetByUsername(username string) (*User, error) {
	var u User
	err := config.DB.Where("username = ?", username).First(&u).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func GetByID(id uint) (*User, error) {
	var u User
	err := config.DB.First(&u, id).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func Create(u *User) error {
	return config.DB.Create(u).Error
}

func Update(u *User) error {
	return config.DB.Save(u).Error
}

func Delete(id uint) error {
	return config.DB.Delete(&User{}, id).Error
}
