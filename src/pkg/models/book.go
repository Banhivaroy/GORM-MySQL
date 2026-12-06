package models

import (
	"github.com/jinzhu/gorm"
	"github.com/Banhivaroy/Go_Bookstore/src/pkg/config"
)

var db *gorm.DB

type Book struct{
	gorm.Model
	Name string `json:"name"`
	Author string `json:"author"`
	Publication string `json:"publication"`
}

func init(){
	config.Connect()
	db = config.GetDB()
	db.AutoMigrate(&Book{})
}

func CreateBook(b *Book) *Book{
	db.NewRecord(b)
	db.Create(b)
	return b
}

func GetAllBooks() []Book{
	var Books []Book
	db.Find(&Books)
	return Books
}

func GetBookById(Id int64) (*Book,*gorm.DB){
	var getBook Book
	db = db.Where("Id=?",Id).Find(&getBook)
	return &getBook,db
}

func DeleteBook(Id int64) Book{
	var book Book
	db.Where("Id=?",Id).Delete(&book)
	return book
}