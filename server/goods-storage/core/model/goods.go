package model

import (
	"time"

	"campusmart/goods-storage/kitex_gen/common"
)

const timeLayout = "2006-01-02 15:04:05"

// Goods 映射 campusmart_goods 库的 goods 表。
type Goods struct {
	GoodID          int64      `gorm:"column:goodID;primaryKey;autoIncrement"`
	PublishUserID   int64      `gorm:"column:publishUserID"`
	Title           string     `gorm:"column:title"`
	Appearance      string     `gorm:"column:appearance"`
	ItemDescription string     `gorm:"column:itemDescription"`
	Price           int64      `gorm:"column:price"`
	PublishTime     *time.Time `gorm:"column:publishTime"`
}

func (Goods) TableName() string { return "goods" }

// Picture 映射 picture 表。
type Picture struct {
	PictureID  int64  `gorm:"column:pictureID;primaryKey;autoIncrement"`
	PictureURL string `gorm:"column:pictureURL"`
	GoodID     int64  `gorm:"column:goodID"`
	UserID     int64  `gorm:"column:userID"`
}

func (Picture) TableName() string { return "picture" }

// GoodsLike 映射 goods_like 表。
type GoodsLike struct {
	LikeID   int64     `gorm:"column:likeID;primaryKey;autoIncrement"`
	UserID   int64     `gorm:"column:userID"`
	GoodID   int64     `gorm:"column:goodID"`
	LikeTime time.Time `gorm:"column:likeTime;autoCreateTime"`
}

func (GoodsLike) TableName() string { return "goods_like" }

// GoodsCollection 映射 goods_collection 表。
type GoodsCollection struct {
	CollectionID   int64     `gorm:"column:collectionID;primaryKey;autoIncrement"`
	UserID         int64     `gorm:"column:userID"`
	GoodID         int64     `gorm:"column:goodID"`
	CollectionTime time.Time `gorm:"column:collectionTime;autoCreateTime"`
}

func (GoodsCollection) TableName() string { return "goods_collection" }

// GoodsWithPicture 是 goods LEFT JOIN picture 的查询投影，
// 替代原先的三表 JOIN（user 那部分改由 RPC 解决）。
type GoodsWithPicture struct {
	Goods
	PictureURL string `gorm:"column:pictureURL"`
}

func (g *Goods) ToThrift() *common.Goods {
	if g == nil {
		return nil
	}
	publishTime := ""
	if g.PublishTime != nil {
		publishTime = g.PublishTime.Format(timeLayout)
	}
	return &common.Goods{
		GoodID:          g.GoodID,
		PublishUserID:   g.PublishUserID,
		Title:           g.Title,
		Appearance:      g.Appearance,
		ItemDescription: g.ItemDescription,
		Price:           g.Price,
		PublishTime:     publishTime,
	}
}

func GoodsFromThrift(g *common.Goods) *Goods {
	if g == nil {
		return nil
	}
	m := &Goods{
		GoodID:          g.GoodID,
		PublishUserID:   g.PublishUserID,
		Title:           g.Title,
		Appearance:      g.Appearance,
		ItemDescription: g.ItemDescription,
		Price:           g.Price,
	}
	if g.PublishTime != "" {
		if t, err := time.ParseInLocation(timeLayout, g.PublishTime, time.Local); err == nil {
			m.PublishTime = &t
		}
	}
	return m
}

// UpdateColumns 构造稀疏更新 map，避免零值把已有列清掉。
func (g *Goods) UpdateColumns() map[string]interface{} {
	cols := map[string]interface{}{}
	if g.PublishUserID != 0 {
		cols["publishUserID"] = g.PublishUserID
	}
	if g.Title != "" {
		cols["title"] = g.Title
	}
	if g.Appearance != "" {
		cols["appearance"] = g.Appearance
	}
	if g.ItemDescription != "" {
		cols["itemDescription"] = g.ItemDescription
	}
	if g.Price != 0 {
		cols["price"] = g.Price
	}
	if g.PublishTime != nil {
		cols["publishTime"] = g.PublishTime
	}
	return cols
}
