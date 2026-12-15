package data

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Movie struct {
	Id       int    `json:"id"`
	Title    string `json:"title"`
	Director string `json:"director"`
	Year     int    `json:"year"`
	AgeLimit int    `json:"ageLimit"` // 0, 7, 11 eller 15
	Rating   int    `json:"rating"`   // Eget betyg 1-5
}

var db *gorm.DB

func openMySql(server, database, username, password string, port int) *gorm.DB {
	url := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		username, password, server, port, database)

	db, err := gorm.Open(mysql.Open(url), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	return db
}

func Init(file, server, database, username, password string, port int) {
	if len(file) == 0 {
		db = openMySql(server, database, username, password, port)
	} else {
		var err error
		db, err = gorm.Open(sqlite.Open(file), &gorm.Config{})
		if err != nil {
			panic("failed to open sqlite: " + err.Error())
		}
	}

	db.AutoMigrate(&Movie{}) // CREATE TABLE om den inte finns

	// Seedning – lite testdata första gången
	var antal int64
	db.Model(&Movie{}).Count(&antal)
	if antal == 0 {
		db.Create(&Movie{Title: "Jönssonligan", Director: "Mikael Ekman", Year: 1981, AgeLimit: 7, Rating: 4})
		db.Create(&Movie{Title: "Låt den rätte komma in", Director: "Tomas Alfredson", Year: 2008, AgeLimit: 15, Rating: 5})
		db.Create(&Movie{Title: "Pippi Långstrump", Director: "Olle Hellbom", Year: 1969, AgeLimit: 0, Rating: 4})
	}
}

func GetAllMovies() []Movie {
	var movies []Movie
	db.Find(&movies)
	return movies
}

func GetSingleMovie(id string) (Movie, error) {
	var movie Movie
	err := db.First(&movie, id).Error
	return movie, err
}

func CreateMovie(movie Movie) (Movie, error) {
	err := db.Create(&movie).Error
	return movie, err
}

func UpdateMovie(movie Movie) (Movie, error) {
	err := db.Save(&movie).Error
	return movie, err
}

func DeleteMovie(movie Movie) error {
	return db.Delete(&movie).Error
}
