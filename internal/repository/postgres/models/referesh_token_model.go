package models

import (
	"time"

	"github.com/bayupaths/portofolio-be/domain/auth"
)

type RefreshTokenModel struct {
	ID        string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string     `gorm:"type:uuid;not null;index;column:user_id"`
	Token     string     `gorm:"type:varchar(255);not null;uniqueIndex;column:token"`
	ExpiresAt time.Time  `gorm:"type:timestamp;not null;column:expires_at"`
	CreatedAt time.Time  `gorm:"type:timestamp;not null;default:CURRENT_TIMESTAMP;column:created_at"`
	RevokedAt *time.Time `gorm:"type:timestamp;column:revoked_at"`
	IsRevoked bool       `gorm:"type:boolean;default:false;not null;column:is_revoked"`
	IPAddress string     `gorm:"type:varchar(45);not null;column:ip_address"`
	UserAgent string     `gorm:"type:varchar(255);not null;column:user_agent"`
}

func (m *RefreshTokenModel) TableName() string {
	return "refresh_tokens"
}

func (m *RefreshTokenModel) ToDomain() *auth.RefreshToken {
	return &auth.RefreshToken{
		ID:        m.ID,
		UserID:    m.UserID,
		Token:     m.Token,
		ExpiresAt: m.ExpiresAt,
		CreatedAt: m.CreatedAt,
		RevokedAt: m.RevokedAt,
		IsRevoked: m.IsRevoked,
		IPAddress: m.IPAddress,
		UserAgent: m.UserAgent,
	}
}

func (m *RefreshTokenModel) FromDomain(r *auth.RefreshToken) {
	m.ID = r.ID
	m.UserID = r.UserID
	m.Token = r.Token
	m.ExpiresAt = r.ExpiresAt
	m.CreatedAt = r.CreatedAt
	m.RevokedAt = r.RevokedAt
	m.IsRevoked = r.IsRevoked
	m.IPAddress = r.IPAddress
	m.UserAgent = r.UserAgent
}

// ToRefreshTokenModel converts domain RefreshToken to RefreshTokenModel (helper function)
func ToRefreshTokenModel(r *auth.RefreshToken) *RefreshTokenModel {
	m := &RefreshTokenModel{}
	m.FromDomain(r)
	return m
}

// ToRefreshTokenModelList converts a list of domain RefreshToken to a list of RefreshTokenModel (helper function)
func ToRefreshTokenModelList(rList []*auth.RefreshToken) []*RefreshTokenModel {
	mList := make([]*RefreshTokenModel, len(rList))
	for i, r := range rList {
		mList[i] = ToRefreshTokenModel(r)
	}
	return mList
}
