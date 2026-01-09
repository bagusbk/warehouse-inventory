package models

import (
	"time"

	"gorm.io/gorm"
)

//
// ==========================
// MASTER TABLES
// ==========================
//

type Supplier struct {
	Supplierpk   uint           `gorm:"primaryKey;column:supplierpk" json:"supplierpk"`
	Suppliername string         `gorm:"column:suppliername" json:"suppliername"`
	CreatedAt    time.Time      `json:"-"`
	UpdatedAt    time.Time      `json:"-"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type Customer struct {
	Customerpk   uint           `gorm:"primaryKey;column:customerpk" json:"customerpk"`
	Customername string         `gorm:"column:customername" json:"customername"`
	CreatedAt    time.Time      `json:"-"`
	UpdatedAt    time.Time      `json:"-"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type Product struct {
	Productpk   uint           `gorm:"primaryKey;column:productpk" json:"productpk"`
	Productname string         `gorm:"column:productname" json:"productname"`
	CreatedAt   time.Time      `json:"-"`
	UpdatedAt   time.Time      `json:"-"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type Warehouse struct {
	Whspk     uint           `gorm:"primaryKey;column:whspk" json:"whspk"`
	Whsname   string         `gorm:"column:whsname" json:"whsname"`
	CreatedAt time.Time      `json:"-"`
	UpdatedAt time.Time      `json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

//
// ==========================
// TRX IN
// ==========================
//

type TrxInHeader struct {
	Trxinpk      uint          `gorm:"primaryKey;column:trxinpk" json:"trxinpk"`
	Trxinno      string        `gorm:"column:trxinno" json:"trxinno"`
	Whsidf       uint          `gorm:"column:whsidf" json:"whsidf"`
	Trxindate    string        `gorm:"column:trxindate" json:"trxindate"`
	Trxinsuppidf uint          `gorm:"column:trxinsuppidf" json:"trxinsuppidf"`
	Trxinnotes   string        `gorm:"column:trxinnotes" json:"trxinnotes"`
	Details      []TrxInDetail `gorm:"foreignKey:Trxindf" json:"details"`
}

type TrxInDetail struct {
	Trxindpk         uint `gorm:"primaryKey;column:trxindpk" json:"trxindpk"`
	Trxindf          uint `gorm:"column:trxindf" json:"trxindf"`
	Trxindproductidf uint `gorm:"column:trxindproductidf" json:"trxindproductidf"`
	Trxindqtydus     int  `gorm:"column:trxindqtydus" json:"trxindqtydus"`
	Trxindqtypcs     int  `gorm:"column:trxindqtypcs" json:"trxindqtypcs"`
}

//
// ==========================
// TRX OUT
// ==========================
//

type TrxOutHeader struct {
	Trxoutpk      uint           `gorm:"primaryKey;column:trxoutpk" json:"trxoutpk"`
	Trxoutno      string         `gorm:"column:trxoutno" json:"trxoutno"`
	Whsidf        uint           `gorm:"column:whsidf" json:"whsidf"`
	Trxoutdate    string         `gorm:"column:trxoutdate" json:"trxoutdate"`
	Trxoutsuppidf uint           `gorm:"column:trxoutsuppidf" json:"trxoutsuppidf"`
	Trxoutnotes   string         `gorm:"column:trxoutnotes" json:"trxoutnotes"`
	Details       []TrxOutDetail `gorm:"foreignKey:Trxoutidf" json:"details"`
}

type TrxOutDetail struct {
	Trxoutdpk         uint `gorm:"primaryKey;column:trxoutdpk" json:"trxoutdpk"`
	Trxoutidf         uint `gorm:"column:trxoutidf" json:"trxoutidf"`
	Trxoutdproductidf uint `gorm:"column:trxoutdproductidf" json:"trxoutdproductidf"`
	Trxoutdqtydus     int  `gorm:"column:trxoutdqtydus" json:"trxoutdqtydus"`
	Trxoutdqtypcs     int  `gorm:"column:trxoutdqtypcs" json:"trxoutdqtypcs"`
}

//
// ==========================
// STOCK REPORT (DUMMY STRUCT)
// ==========================
//

type StockReport struct {
	Warehouse string `json:"warehouse"`
	Product   string `json:"product"`
	QtyDus    int    `json:"qtyDus"`
	QtyPcs    int    `json:"qtyPcs"`
}
