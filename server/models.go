package main

import (
	"time"

	"gorm.io/gorm"
)

type Users struct {
	gorm.Model
	Email        string `gorm:"size:100;not null"`
	PasswordHash string `gorm:"not null"`
}

type Groups struct {
	gorm.Model
	Name string `gorm:"size:100;not null"`
}

type Students struct {
	gorm.Model
	Name       string    `gorm:"size:100;not null"`
	Surname    string    `gorm:"size:100;not null"`
	Patronymic string    `gorm:"size:100;not null"`
	BirthDate  time.Time `gorm:"time:date;not null"`
	GroupID    uint      `gorm:"not null"`
	Group      Groups    `gorm:"foreignKey:GroupID"`
}

type Subjects struct {
	gorm.Model
	Name string `gorm:"size:100;not null"`
}

type Teachers struct {
	gorm.Model
	Name       string    `gorm:"size:100;not null"`
	Surname    string    `gorm:"size:100;not null"`
	Patronymic string    `gorm:"size:100;not null"`
	BirthDate  time.Time `gorm:"time:date;not null"`
}

type Lessons struct {
	gorm.Model
	Date      time.Time `gorm:"time:date;not null"`
	SubjectID uint      `gorm:"not null"`
	Subject   Subjects  `gorm:"foreignKey:SubjectID"`
	GroupID   uint      `gorm:"not null"`
	Group     Groups    `gorm:"foreignKey:GroupID"`
}

type Visits struct {
	gorm.Model
	Date      time.Time `gorm:"time:date;not null"`
	LessonID  uint      `gorm:"not null"`
	Lesson    Lessons   `gorm:"foreignKey:LessonID"`
	StudentID uint      `gorm:"not null"`
	Student   Students  `gorm:"foreignKey:StudentID"`
}
