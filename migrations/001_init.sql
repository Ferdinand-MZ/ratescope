-- Skema Basis Data PostgreSQL 16+ (3NF - 9 Tabel)
-- SPK Pemilihan Deposito Bank Terbaik Menggunakan Metode SAW

CREATE TABLE IF NOT EXISTS users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    nama_lengkap VARCHAR(150) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('admin', 'analis', 'investor')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS alternatif_bank (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kode_alternatif VARCHAR(20) NOT NULL,
    nama_bank VARCHAR(150) NOT NULL,
    nama_produk VARCHAR(150) NOT NULL,
    kategori_bank VARCHAR(20) NOT NULL CHECK (kategori_bank IN ('konvensional', 'syariah', 'digital')),
    dijamin_lps BOOLEAN NOT NULL DEFAULT TRUE,
    keterangan TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_alternatif_bank_kode_active
    ON alternatif_bank (kode_alternatif)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS kriteria (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kode_kriteria VARCHAR(20) NOT NULL,
    nama_kriteria VARCHAR(150) NOT NULL,
    sifat VARCHAR(10) NOT NULL CHECK (sifat IN ('benefit', 'cost')),
    bobot NUMERIC(5,4) NOT NULL CHECK (bobot > 0 AND bobot <= 1),
    satuan VARCHAR(50) NOT NULL,
    deskripsi TEXT NOT NULL DEFAULT '',
    urutan INTEGER NOT NULL DEFAULT 1,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_kriteria_kode_active
    ON kriteria (kode_kriteria)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS nilai_alternatif (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    alternatif_id BIGINT NOT NULL REFERENCES alternatif_bank(id) ON DELETE RESTRICT,
    kriteria_id BIGINT NOT NULL REFERENCES kriteria(id) ON DELETE RESTRICT,
    nilai NUMERIC(15,4) NOT NULL CHECK (nilai >= 0),
    sumber_data VARCHAR(255) NOT NULL DEFAULT '',
    tanggal_berlaku DATE NOT NULL DEFAULT CURRENT_DATE,
    updated_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (alternatif_id, kriteria_id)
);

CREATE TABLE IF NOT EXISTS evaluasi_saw (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kode_evaluasi VARCHAR(50) NOT NULL UNIQUE,
    judul_evaluasi VARCHAR(200) NOT NULL,
    periode_evaluasi VARCHAR(100) NOT NULL,
    dibuat_oleh BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    bobot_snapshot_json JSONB NOT NULL,
    nilai_ekstrem_json JSONB NOT NULL,
    is_latest BOOLEAN NOT NULL DEFAULT FALSE,
    catatan TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS evaluasi_saw_detail (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    evaluasi_id BIGINT NOT NULL REFERENCES evaluasi_saw(id) ON DELETE CASCADE,
    alternatif_id BIGINT NOT NULL REFERENCES alternatif_bank(id) ON DELETE RESTRICT,
    kode_alternatif_snapshot VARCHAR(20) NOT NULL,
    nama_bank_snapshot VARCHAR(150) NOT NULL,
    kategori_bank_snapshot VARCHAR(20) NOT NULL,
    nilai_preferensi NUMERIC(8,4) NOT NULL,
    peringkat INTEGER NOT NULL,
    kategori_rekomendasi VARCHAR(50) NOT NULL,
    rincian_matriks_json JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_evaluasi_saw_detail_eval_peringkat
    ON evaluasi_saw_detail (evaluasi_id, peringkat);

CREATE TABLE IF NOT EXISTS simulasi_investor (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    nama_skenario VARCHAR(150) NOT NULL,
    filter_kategori_bank VARCHAR(20) NOT NULL DEFAULT '',
    filter_maks_setoran NUMERIC(15,4),
    rekomendasi_terbaik_id BIGINT REFERENCES alternatif_bank(id) ON DELETE SET NULL,
    skor_terbaik NUMERIC(8,4) NOT NULL DEFAULT 0,
    hasil_ringkasan_json JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS simulasi_investor_bobot (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    simulasi_id BIGINT NOT NULL REFERENCES simulasi_investor(id) ON DELETE CASCADE,
    kriteria_id BIGINT NOT NULL REFERENCES kriteria(id) ON DELETE RESTRICT,
    bobot_kustom NUMERIC(5,4) NOT NULL CHECK (bobot_kustom > 0 AND bobot_kustom <= 1),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (simulasi_id, kriteria_id)
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    aksi VARCHAR(50) NOT NULL,
    nama_tabel VARCHAR(100) NOT NULL DEFAULT '',
    record_id BIGINT,
    data_lama_json JSONB,
    data_baru_json JSONB,
    ip_address VARCHAR(64) NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_aksi ON audit_logs (aksi);
