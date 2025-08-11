package database

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"gin_online_mall/internal/model"
)

var DB *gorm.DB

func InitMySQL(vip *viper.Viper) {
	username := vip.GetString("mysql.username")
	password := vip.GetString("mysql.password")
	host := vip.GetString("mysql.host")
	port := vip.GetString("mysql.port")
	database := vip.GetString("mysql.database")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		username, password, host, port, database)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// AutoMigrate tables
	DB.AutoMigrate(&model.User{}, &model.Product{}, &model.Category{}, &model.CartItem{}, &model.Order{}, &model.OrderItem{}, &model.Coupon{}, &model.UserCoupon{}, &model.ProductHistory{}, &model.ProductFavorite{}, &model.OrderReview{}, &model.Payment{}, &model.FlashSale{}, &model.DistributedTransaction{})

	fmt.Println("Connected to MySQL database successfully!")
}
