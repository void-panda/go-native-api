package models

type Author struct {
	BaseModel
	Name   string `gorm:"type:varchar(100); not null" json:"name"`
	Gender string `gorm:"type:char(1); not null" json:"gender"`
	Email  string `gorm:"type:varchar(100); not null" json:"email"`
	Age    int    `gorm:"integer; not null" json:"age"`
	Books  []Book `gorm:"foreignKey:AuthorID" json:"-"` // Has Many
}
