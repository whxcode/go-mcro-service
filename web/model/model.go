package model

import (
	"time"

	"gorm.io/gorm"
)

/* 用户表 */
type User struct {
	ID           int    `gorm:"primaryKey;autoIncrement" json:"user_id"`
	Name         string `gorm:"size:32" json:"name"`
	PasswordHash string `gorm:"column:password_hash;size:128" json:"password"`
	Mobile       string `gorm:"size:11;uniqueIndex" json:"mobile"`
	RealName     string `gorm:"column:real_name;size:32" json:"real_name"`
	IDCard       string `gorm:"column:id_card;size:20" json:"id_card"`
	AvatarURL    string `gorm:"column:avatar_url;size:256" json:"avatar_url"`

	// 一对多关联（GORM 会自动根据外键建关联，不额外建列）
	Houses []House      `gorm:"foreignKey:UserID" json:"houses"`
	Orders []OrderHouse `gorm:"foreignKey:UserID" json:"orders"`
}

/* 区域表 */
type Area struct {
	ID     int     `gorm:"primaryKey;autoIncrement" json:"aid"`
	Name   string  `gorm:"size:32" json:"aname"`
	Houses []House `gorm:"foreignKey:AreaID" json:"houses"`
}

/* 设施表 */
type Facility struct {
	ID     int     `gorm:"primaryKey;autoIncrement" json:"fid"`
	Name   string  `gorm:"size:32"`
	Houses []House `gorm:"many2many:house_facilities;"` // 多对多
}

/* 房屋表 */
type House struct {
	ID            int       `gorm:"primaryKey;autoIncrement" json:"house_id"`
	UserID        int       `gorm:"index" json:"user_id"`
	AreaID        int       `gorm:"index" json:"area_id"`
	Title         string    `gorm:"size:64" json:"title"`
	Price         int       `gorm:"default:0" json:"price"`
	Address       string    `gorm:"size:512;default:''" json:"address"`
	RoomCount     int       `gorm:"column:room_count;default:1" json:"room_count"`
	Acreage       int       `gorm:"default:0" json:"acreage"`
	Unit          string    `gorm:"size:32;default:''" json:"unit"`
	Capacity      int       `gorm:"default:1" json:"capacity"`
	Beds          string    `gorm:"size:64;default:''" json:"beds"`
	Deposit       int       `gorm:"default:0" json:"deposit"`
	MinDays       int       `gorm:"column:min_days;default:1" json:"min_days"`
	MaxDays       int       `gorm:"column:max_days;default:0" json:"max_days"`
	OrderCount    int       `gorm:"column:order_count;default:0" json:"order_count"`
	IndexImageURL string    `gorm:"column:index_image_url;size:256;default:''" json:"index_image_url"`
	Ctime         time.Time `gorm:"column:ctime;autoCreateTime" json:"ctime"`

	// 关联对象，方便业务里直接访问 House.User / House.Area
	User       *User        `gorm:"foreignKey:UserID" json:"-"`
	Area       *Area        `gorm:"foreignKey:AreaID" json:"-"`
	Facilities []Facility   `gorm:"many2many:house_facilities;" json:"facilities"`
	Images     []HouseImage `gorm:"foreignKey:HouseID" json:"img_urls"`
	Orders     []OrderHouse `gorm:"foreignKey:HouseID" json:"orders"`
}

/* 房屋图片表 */
type HouseImage struct {
	ID      int    `gorm:"primaryKey;autoIncrement" json:"house_image_id"`
	URL     string `gorm:"column:url;size:256" json:"url"`
	HouseID int    `gorm:"index" json:"house_id"`
	House   *House `gorm:"foreignKey:HouseID" json:"-"`
}

const (
	ORDER_STATUS_WAIT_ACCEPT  = "WAIT_ACCEPT"
	ORDER_STATUS_WAIT_PAYMENT = "WAIT_PAYMENT"
	ORDER_STATUS_PAID         = "PAID"
	ORDER_STATUS_WAIT_COMMENT = "WAIT_COMMENT"
	ORDER_STATUS_COMPLETE     = "COMPLETE"
	ORDER_STATUS_CANCELED     = "CONCELED"
	ORDER_STATUS_REJECTED     = "REJECTED"
)

/* 订单表 */
type OrderHouse struct {
	ID         int       `gorm:"primaryKey;autoIncrement" json:"order_id"`
	UserID     int       `gorm:"index" json:"user_id"`
	HouseID    int       `gorm:"index" json:"house_id"`
	BeginDate  time.Time `gorm:"column:begin_date"` // 起始时间
	EndDate    time.Time `gorm:"column:end_date"`   // 结束时间
	Days       int
	HousePrice int `gorm:"column:house_price"`
	Amount     int
	Status     string    `gorm:"size:32;default:WAIT_ACCEPT"`
	Comment    string    `gorm:"size:512"`
	Ctime      time.Time `gorm:"column:ctime;autoUpdateTime" json:"ctime"`
	Credit     bool

	User  *User  `gorm:"foreignKey:UserID" json:"-"`
	House *House `gorm:"foreignKey:HouseID" json:"-"`
}

const (
	HOME_PAGE_MAX_HOUSES     = 5
	HOUSE_LIST_PAGE_CAPACITY = 2
)

// 首页/列表用的简化房屋信息
func (h *House) ToHouseInfo() interface{} {
	areaName := ""
	if h.Area != nil {
		areaName = h.Area.Name
	}
	userAvatar := ""
	if h.User != nil {
		userAvatar = h.User.AvatarURL
	}
	return map[string]interface{}{
		"house_id":    h.ID,
		"title":       h.Title,
		"price":       h.Price,
		"area_name":   areaName,
		"img_url":     h.IndexImageURL,
		"room_count":  h.RoomCount,
		"order_count": h.OrderCount,
		"address":     h.Address,
		"user_avatar": userAvatar,
		"ctime":       h.Ctime.Format("2006-01-02 15:04:05"),
	}
}

// 房屋详情
func (h *House) ToOneHouseDesc() interface{} {
	houseDesc := map[string]interface{}{
		"hid":        h.ID,
		"title":      h.Title,
		"price":      h.Price,
		"address":    h.Address,
		"room_count": h.RoomCount,
		"acreage":    h.Acreage,
		"unit":       h.Unit,
		"capacity":   h.Capacity,
		"beds":       h.Beds,
		"deposit":    h.Deposit,
		"min_days":   h.MinDays,
		"max_days":   h.MaxDays,
	}

	if h.User != nil {
		houseDesc["user_id"] = h.User.ID
		houseDesc["user_name"] = h.User.Name
		houseDesc["user_avatar"] = h.User.AvatarURL
	}

	imgUrls := make([]string, 0, len(h.Images))
	for _, img := range h.Images {
		imgUrls = append(imgUrls, img.URL)
	}
	houseDesc["img_urls"] = imgUrls

	facilities := make([]int, 0, len(h.Facilities))
	for _, f := range h.Facilities {
		facilities = append(facilities, f.ID)
	}
	houseDesc["facilities"] = facilities

	// 查询评论（使用 GORM）
	comments := []interface{}{}
	var orders []OrderHouse
	DB.Where("house_id = ? AND status = ?", h.ID, ORDER_STATUS_COMPLETE).
		Order("ctime desc").
		Limit(10).
		Preload("User").
		Find(&orders)

	for _, o := range orders {
		username := "匿名用户"
		if o.User != nil && o.User.Name != "" {
			username = o.User.Name
		}
		comments = append(comments, map[string]string{
			"comment":   o.Comment,
			"user_name": username,
			"ctime":     o.Ctime.Format("2006-01-02 15:04:05"),
		})
	}
	houseDesc["comments"] = comments

	return houseDesc
}

// 订单信息
func (o *OrderHouse) ToOrderInfo() interface{} {
	title := ""
	imgURL := ""
	if o.House != nil {
		title = o.House.Title
		imgURL = o.House.IndexImageURL
	}
	return map[string]interface{}{
		"order_id":   o.ID,
		"title":      title,
		"img_url":    imgURL,
		"start_date": o.BeginDate.Format("2006-01-02 15:04:05"),
		"end_date":   o.EndDate.Format("2006-01-02 15:04:05"),
		"ctime":      o.Ctime.Format("2006-01-02 15:04:05"),
		"days":       o.Days,
		"amount":     o.Amount,
		"status":     o.Status,
		"comment":    o.Comment,
		"credit":     o.Credit,
	}
}

// 全局 DB 实例，业务层直接用 models.DB
var DB *gorm.DB

// 数据库初始化：GORM + AutoMigrate
func init() {
	/*
		dsn := "root:123456@tcp(127.0.0.1:3306)/go_micro_server?charset=utf8mb4&parseTime=True&loc=Local"

		db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			panic("failed to connect mysql: " + err.Error())
		}

		sqlDB, err := db.DB()
		if err != nil {
			panic(err)
		}
		sqlDB.SetMaxOpenConns(50)
		sqlDB.SetMaxIdleConns(10)

		DB = db

		// 自动建表/同步表结构
		err = DB.AutoMigrate(
			&User{},
			&Area{},
			&Facility{},
			&House{},
			&HouseImage{},
			&OrderHouse{},
		)
		if err != nil {
			panic("AutoMigrate failed: " + err.Error())
		}
	*/
}
