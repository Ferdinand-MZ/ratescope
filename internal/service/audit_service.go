package service

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"strings"

	"spk-deposito/internal/model"
	"spk-deposito/internal/repository"
)

type AuditService struct {
	repo *repository.AuditRepository
}

func NewAuditService(repo *repository.AuditRepository) *AuditService {
	return &AuditService{repo: repo}
}

func (s *AuditService) Log(
	ctx context.Context,
	db repository.DBTX,
	userID *int64,
	aksi string,
	namaTabel string,
	recordID *int64,
	dataLama any,
	dataBaru any,
	r *http.Request,
) {
	var lamaJSON, baruJSON json.RawMessage
	if dataLama != nil {
		if b, err := json.Marshal(dataLama); err == nil {
			lamaJSON = b
		}
	}
	if dataBaru != nil {
		if b, err := json.Marshal(dataBaru); err == nil {
			baruJSON = b
		}
	}

	ip := ""
	ua := ""
	if r != nil {
		ip = ExtractClientIP(r)
		ua = r.UserAgent()
		if len(ua) > 512 {
			ua = ua[:512]
		}
	}

	entry := &model.AuditLog{
		UserID:       userID,
		Aksi:         aksi,
		NamaTabel:    namaTabel,
		RecordID:     recordID,
		DataLamaJSON: lamaJSON,
		DataBaruJSON: baruJSON,
		IPAddress:    ip,
		UserAgent:    ua,
	}
	if err := s.repo.Insert(ctx, db, entry); err != nil {
		log.Printf("[AUDIT ERROR] gagal menyimpan log aksi=%s tabel=%s: %v", aksi, namaTabel, err)
	}
}

func ExtractClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			ip := strings.TrimSpace(parts[0])
			if ip != "" {
				return ip
			}
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
