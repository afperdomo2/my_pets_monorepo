package models

import "time"

// RefreshToken representa una sesión de refresh token emitida al usuario.
// Se guarda el hash del token (nunca el token en claro) para poder revocarlo
// y detectar reutilización después de una rotación.
type RefreshToken struct {
	ID        string     `json:"-" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID    string     `json:"-" gorm:"type:uuid;not null;index;constraint:OnDelete:CASCADE"`
	TokenHash string     `json:"-" gorm:"type:char(64);not null;uniqueIndex"`
	FamilyID  string     `json:"-" gorm:"type:uuid;not null;index"`
	ExpiresAt time.Time  `json:"-" gorm:"type:timestamptz;not null;index"`
	RevokedAt *time.Time `json:"-" gorm:"type:timestamptz;default:null"`
	CreatedAt time.Time  `json:"-" gorm:"type:timestamptz;not null;default:now()"`

	User User `json:"-" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}
