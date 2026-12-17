package model

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

type Role string

const (
	RoleAdmin    Role = "admin"
	RoleAnalis   Role = "analis"
	RoleInvestor Role = "investor"
)

type User struct {
	ID           int64      `json:"id"`
	NamaLengkap  string     `json:"nama_lengkap"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"-"`
	Role         Role       `json:"role"`
	IsActive     bool       `json:"is_active"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type AlternatifBank struct {
	ID             int64      `json:"id"`
	KodeAlternatif string     `json:"kode_alternatif"`
	NamaBank       string     `json:"nama_bank"`
	NamaProduk     string     `json:"nama_produk"`
	KategoriBank   string     `json:"kategori_bank"`
	DijaminLPS     bool       `json:"dijamin_lps"`
	Keterangan     string     `json:"keterangan"`
	IsActive       bool       `json:"is_active"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`
}

type Kriteria struct {
	ID           int64           `json:"id"`
	KodeKriteria string          `json:"kode_kriteria"`
	NamaKriteria string          `json:"nama_kriteria"`
	Sifat        string          `json:"sifat"` // "benefit" | "cost"
	Bobot        decimal.Decimal `json:"bobot"`
	Satuan       string          `json:"satuan"`
	Deskripsi    string          `json:"deskripsi"`
	Urutan       int             `json:"urutan"`
	IsActive     bool            `json:"is_active"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	DeletedAt    *time.Time      `json:"deleted_at,omitempty"`
}

type NilaiAlternatif struct {
	ID             int64           `json:"id"`
	AlternatifID   int64           `json:"alternatif_id"`
	KriteriaID     int64           `json:"kriteria_id"`
	Nilai          decimal.Decimal `json:"nilai"`
	SumberData     string          `json:"sumber_data"`
	TanggalBerlaku time.Time       `json:"tanggal_berlaku"`
	UpdatedBy      *int64          `json:"updated_by,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type EvaluasiSAW struct {
	ID                int64               `json:"id"`
	KodeEvaluasi      string              `json:"kode_evaluasi"`
	JudulEvaluasi     string              `json:"judul_evaluasi"`
	PeriodeEvaluasi   string              `json:"periode_evaluasi"`
	DibuatOleh        int64               `json:"dibuat_oleh"`
	DibuatOlehNama    string              `json:"dibuat_oleh_nama,omitempty"`
	BobotSnapshotJSON json.RawMessage     `json:"bobot_snapshot_json"`
	NilaiEkstremJSON  json.RawMessage     `json:"nilai_ekstrem_json"`
	IsLatest          bool                `json:"is_latest"`
	Catatan           string              `json:"catatan"`
	CreatedAt         time.Time           `json:"created_at"`
	Details           []EvaluasiSAWDetail `json:"details,omitempty"`
}

type EvaluasiSAWDetail struct {
	ID                     int64           `json:"id"`
	EvaluasiID             int64           `json:"evaluasi_id"`
	AlternatifID           int64           `json:"alternatif_id"`
	KodeAlternatifSnapshot string          `json:"kode_alternatif_snapshot"`
	NamaBankSnapshot       string          `json:"nama_bank_snapshot"`
	KategoriBankSnapshot   string          `json:"kategori_bank_snapshot"`
	NilaiPreferensi        decimal.Decimal `json:"nilai_preferensi"`
	Peringkat              int             `json:"peringkat"`
	KategoriRekomendasi    string          `json:"kategori_rekomendasi"`
	RincianMatriksJSON     json.RawMessage `json:"rincian_matriks_json"`
	CreatedAt              time.Time       `json:"created_at"`
}

type SimulasiInvestor struct {
	ID                   int64                   `json:"id"`
	UserID               int64                   `json:"user_id"`
	NamaSkenario         string                  `json:"nama_skenario"`
	FilterKategoriBank   string                  `json:"filter_kategori_bank"`
	FilterMaksSetoran    *decimal.Decimal        `json:"filter_maks_setoran,omitempty"`
	RekomendasiTerbaikID *int64                  `json:"rekomendasi_terbaik_id,omitempty"`
	SkorTerbaik          decimal.Decimal         `json:"skor_terbaik"`
	HasilRingkasanJSON   json.RawMessage         `json:"hasil_ringkasan_json"`
	CreatedAt            time.Time               `json:"created_at"`
	UpdatedAt            time.Time               `json:"updated_at"`
	BobotList            []SimulasiInvestorBobot `json:"bobot_list,omitempty"`
}

type SimulasiInvestorBobot struct {
	ID          int64           `json:"id"`
	SimulasiID  int64           `json:"simulasi_id"`
	KriteriaID  int64           `json:"kriteria_id"`
	BobotKustom decimal.Decimal `json:"bobot_kustom"`
	CreatedAt   time.Time       `json:"created_at"`
}

type AuditLog struct {
	ID           int64           `json:"id"`
	UserID       *int64          `json:"user_id,omitempty"`
	UserEmail    string          `json:"user_email,omitempty"`
	UserNama     string          `json:"user_nama,omitempty"`
	Aksi         string          `json:"aksi"`
	NamaTabel    string          `json:"nama_tabel"`
	RecordID     *int64          `json:"record_id,omitempty"`
	DataLamaJSON json.RawMessage `json:"data_lama_json,omitempty"`
	DataBaruJSON json.RawMessage `json:"data_baru_json,omitempty"`
	IPAddress    string          `json:"ip_address"`
	UserAgent    string          `json:"user_agent"`
	CreatedAt    time.Time       `json:"created_at"`
}

// SAW computation DTOs
type SAWCriterionResult struct {
	KriteriaID   int64           `json:"kriteria_id"`
	KodeKriteria string          `json:"kode_kriteria"`
	NamaKriteria string          `json:"nama_kriteria"`
	Sifat        string          `json:"sifat"`
	Satuan       string          `json:"satuan"`
	Bobot        decimal.Decimal `json:"bobot"`
	NilaiAktual  decimal.Decimal `json:"nilai_aktual"`
	NilaiEkstrem decimal.Decimal `json:"nilai_ekstrem"`
	Rij          decimal.Decimal `json:"rij"`
	RijDisplay   string          `json:"rij_display"`
	Kontribusi   decimal.Decimal `json:"kontribusi"`
	KontribusiDisplay string     `json:"kontribusi_display"`
}

type SAWAlternativeResult struct {
	AlternatifID        int64                `json:"alternatif_id"`
	KodeAlternatif      string               `json:"kode_alternatif"`
	NamaBank            string               `json:"nama_bank"`
	NamaProduk          string               `json:"nama_produk"`
	KategoriBank        string               `json:"kategori_bank"`
	DijaminLPS          bool                 `json:"dijamin_lps"`
	NilaiPreferensi     decimal.Decimal      `json:"nilai_preferensi"`
	NilaiPreferensiStr  string               `json:"nilai_preferensi_display"`
	Peringkat           int                  `json:"peringkat"`
	KategoriRekomendasi string               `json:"kategori_rekomendasi"`
	Rincian             []SAWCriterionResult `json:"rincian"`
	DeltaPeringkat      *int                 `json:"delta_peringkat,omitempty"`
	PeringkatResmi      *int                 `json:"peringkat_resmi,omitempty"`
}

type SAWEkstremSnapshot struct {
	KriteriaID   int64           `json:"kriteria_id"`
	KodeKriteria string          `json:"kode_kriteria"`
	NamaKriteria string          `json:"nama_kriteria"`
	Sifat        string          `json:"sifat"`
	Satuan       string          `json:"satuan"`
	Bobot        decimal.Decimal `json:"bobot"`
	TipeEkstrem  string          `json:"tipe_ekstrem"` // "max" or "min"
	NilaiEkstrem decimal.Decimal `json:"nilai_ekstrem"`
}

type SAWComputationResult struct {
	Kriteria      []Kriteria             `json:"kriteria"`
	NilaiEkstrem  []SAWEkstremSnapshot   `json:"nilai_ekstrem"`
	Hasil         []SAWAlternativeResult `json:"hasil"`
	TotalBobot    decimal.Decimal        `json:"total_bobot"`
}

type InterestEstimationRequest struct {
	Pokok      decimal.Decimal `json:"pokok"`
	SukuBunga  decimal.Decimal `json:"suku_bunga"`
	TenorBulan int             `json:"tenor_bulan"`
}

type InterestEstimationResult struct {
	Pokok          decimal.Decimal `json:"pokok"`
	SukuBunga      decimal.Decimal `json:"suku_bunga"`
	TenorBulan     int             `json:"tenor_bulan"`
	BungaKotor     decimal.Decimal `json:"bunga_kotor"`
	TarifPajak     decimal.Decimal `json:"tarif_pajak"`
	PPhFinal       decimal.Decimal `json:"pph_final"`
	BungaBersih    decimal.Decimal `json:"bunga_bersih"`
	TotalAkhir     decimal.Decimal `json:"total_akhir"`
	KenaPajak      bool            `json:"kena_pajak"`
	DisclaimerText string          `json:"disclaimer"`
}
