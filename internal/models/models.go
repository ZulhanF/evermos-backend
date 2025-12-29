package models

import (
	"time"

	"gorm.io/gorm"
)

// User model
type User struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Nama          string         `gorm:"type:varchar(255);not null" json:"nama"`
	KataSandi     string         `gorm:"type:varchar(255);not null" json:"kata_sandi,omitempty"`
	NoTelp        string         `gorm:"type:varchar(15);unique;not null" json:"no_telp"`
	TanggalLahir  string         `gorm:"type:varchar(50)" json:"tanggal_Lahir"`
	Tentang       string         `gorm:"type:text" json:"tentang"`
	Pekerjaan     string         `gorm:"type:varchar(100)" json:"pekerjaan"`
	Email         string         `gorm:"type:varchar(100);unique;not null" json:"email"`
	IDProvinsi    string         `gorm:"type:varchar(10)" json:"-"`
	IDKota        string         `gorm:"type:varchar(10)" json:"-"`
	IsAdmin       bool           `gorm:"default:false" json:"is_admin,omitempty"`
	CreatedAt     time.Time      `json:"-"`
	UpdatedAt     time.Time      `json:"-"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Toko    *Toko     `gorm:"foreignKey:UserID" json:"toko,omitempty"`
	Alamats []Alamat  `gorm:"foreignKey:UserID" json:"alamats,omitempty"`
	Trxs    []Trx     `gorm:"foreignKey:UserID" json:"trxs,omitempty"`
}

// Toko model
type Toko struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	NamaToko  string         `gorm:"type:varchar(255);not null" json:"nama_toko"`
	UrlFoto   string         `gorm:"type:text" json:"url_foto"`
	UserID    uint           `gorm:"not null" json:"user_id,omitempty"`
	CreatedAt time.Time      `json:"-"`
	UpdatedAt time.Time      `json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	User     *User     `gorm:"foreignKey:UserID" json:"-"`
	Products []Product `gorm:"foreignKey:TokoID" json:"products,omitempty"`
}

// Category model
type Category struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	NamaCategory  string         `gorm:"type:varchar(255);not null" json:"nama_category"`
	CreatedAt     time.Time      `json:"-"`
	UpdatedAt     time.Time      `json:"-"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Products []Product `gorm:"foreignKey:CategoryID" json:"products,omitempty"`
}

// Product model
type Product struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	NamaProduk    string         `gorm:"type:varchar(255);not null" json:"nama_produk"`
	Slug          string         `gorm:"type:varchar(255);unique" json:"slug"`
	HargaReseller int            `gorm:"type:int" json:"harga_reseler"`
	HargaKonsumen int            `gorm:"type:int" json:"harga_konsumen"`
	Stok          int            `gorm:"type:int;default:0" json:"stok"`
	Deskripsi     string         `gorm:"type:text" json:"deskripsi"`
	TokoID        uint           `gorm:"not null" json:"-"`
	CategoryID    uint           `gorm:"not null" json:"-"`
	CreatedAt     time.Time      `json:"-"`
	UpdatedAt     time.Time      `json:"-"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Toko      *Toko         `gorm:"foreignKey:TokoID" json:"toko,omitempty"`
	Category  *Category     `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Photos    []FotoProduct `gorm:"foreignKey:ProductID" json:"photos,omitempty"`
}

// FotoProduct model
type FotoProduct struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	ProductID uint           `gorm:"not null" json:"product_id"`
	Url       string         `gorm:"type:text" json:"url"`
	CreatedAt time.Time      `json:"-"`
	UpdatedAt time.Time      `json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Product *Product `gorm:"foreignKey:ProductID" json:"-"`
}

// Alamat model
type Alamat struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	JudulAlamat   string         `gorm:"type:varchar(255);not null" json:"judul_alamat"`
	NamaPenerima  string         `gorm:"type:varchar(255);not null" json:"nama_penerima"`
	NoTelp        string         `gorm:"type:varchar(15);not null" json:"no_telp"`
	DetailAlamat  string         `gorm:"type:text;not null" json:"detail_alamat"`
	UserID        uint           `gorm:"not null" json:"-"`
	CreatedAt     time.Time      `json:"-"`
	UpdatedAt     time.Time      `json:"-"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	User *User `gorm:"foreignKey:UserID" json:"-"`
}

// Trx model (Transaction)
type Trx struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	UserID       uint           `gorm:"not null" json:"-"`
	AlamatKirim  uint           `gorm:"not null" json:"-"`
	HargaTotal   int            `gorm:"type:int" json:"harga_total"`
	KodeInvoice  string         `gorm:"type:varchar(100);unique" json:"kode_invoice"`
	MethodBayar  string         `gorm:"type:varchar(50)" json:"method_bayar"`
	CreatedAt    time.Time      `json:"-"`
	UpdatedAt    time.Time      `json:"-"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	User         *User        `gorm:"foreignKey:UserID" json:"-"`
	AlamatKirimData *Alamat   `gorm:"foreignKey:AlamatKirim" json:"alamat_kirim,omitempty"`
	DetailTrx    []DetailTrx  `gorm:"foreignKey:TrxID" json:"detail_trx,omitempty"`
}

// DetailTrx model
type DetailTrx struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	TrxID       uint           `gorm:"not null" json:"-"`
	ProductID   uint           `gorm:"not null" json:"-"`
	TokoID      uint           `gorm:"not null" json:"-"`
	Kuantitas   int            `gorm:"type:int" json:"kuantitas"`
	HargaTotal  int            `gorm:"type:int" json:"harga_total"`
	CreatedAt   time.Time      `json:"-"`
	UpdatedAt   time.Time      `json:"-"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Trx     *Trx     `gorm:"foreignKey:TrxID" json:"-"`
	Product *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Toko    *Toko    `gorm:"foreignKey:TokoID" json:"toko,omitempty"`
}

// LogProduct model
type LogProduct struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	ProductID     uint           `gorm:"not null" json:"product_id"`
	NamaProduk    string         `gorm:"type:varchar(255)" json:"nama_produk"`
	Slug          string         `gorm:"type:varchar(255)" json:"slug"`
	HargaReseller int            `gorm:"type:int" json:"harga_reseller"`
	HargaKonsumen int            `gorm:"type:int" json:"harga_konsumen"`
	Deskripsi     string         `gorm:"type:text" json:"deskripsi"`
	TokoID        uint           `gorm:"not null" json:"toko_id"`
	CategoryID    uint           `gorm:"not null" json:"category_id"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}
