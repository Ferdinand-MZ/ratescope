# Database Schema (PostgreSQL 16+)

Source: `migrations/001_init.sql`

## Schema Summary

| Table | PK | FK | Columns & Types |
|---|---|---|---|
| `users` | `id` | — | `id` BIGINT, `nama_lengkap` VARCHAR(150), `email` VARCHAR(255), `password_hash` TEXT, `role` VARCHAR(20), `is_active` BOOLEAN, `last_login_at` TIMESTAMPTZ, `created_at` TIMESTAMPTZ, `updated_at` TIMESTAMPTZ |
| `alternatif_bank` | `id` | — | `id` BIGINT, `kode_alternatif` VARCHAR(20), `nama_bank` VARCHAR(150), `nama_produk` VARCHAR(150), `kategori_bank` VARCHAR(20), `dijamin_lps` BOOLEAN, `keterangan` TEXT, `is_active` BOOLEAN, `created_at` TIMESTAMPTZ, `updated_at` TIMESTAMPTZ, `deleted_at` TIMESTAMPTZ |
| `kriteria` | `id` | — | `id` BIGINT, `kode_kriteria` VARCHAR(20), `nama_kriteria` VARCHAR(150), `sifat` VARCHAR(10), `bobot` NUMERIC(5,4), `satuan` VARCHAR(50), `deskripsi` TEXT, `urutan` INTEGER, `is_active` BOOLEAN, `created_at` TIMESTAMPTZ, `updated_at` TIMESTAMPTZ, `deleted_at` TIMESTAMPTZ |
| `nilai_alternatif` | `id` | `alternatif_id` → `alternatif_bank(id)`, `kriteria_id` → `kriteria(id)`, `updated_by` → `users(id)` | `id` BIGINT, `alternatif_id` BIGINT, `kriteria_id` BIGINT, `nilai` NUMERIC(15,4), `sumber_data` VARCHAR(255), `tanggal_berlaku` DATE, `updated_by` BIGINT, `created_at` TIMESTAMPTZ, `updated_at` TIMESTAMPTZ |
| `evaluasi_saw` | `id` | `dibuat_oleh` → `users(id)` | `id` BIGINT, `kode_evaluasi` VARCHAR(50), `judul_evaluasi` VARCHAR(200), `periode_evaluasi` VARCHAR(100), `dibuat_oleh` BIGINT, `bobot_snapshot_json` JSONB, `nilai_ekstrem_json` JSONB, `is_latest` BOOLEAN, `catatan` TEXT, `created_at` TIMESTAMPTZ |
| `evaluasi_saw_detail` | `id` | `evaluasi_id` → `evaluasi_saw(id)`, `alternatif_id` → `alternatif_bank(id)` | `id` BIGINT, `evaluasi_id` BIGINT, `alternatif_id` BIGINT, `kode_alternatif_snapshot` VARCHAR(20), `nama_bank_snapshot` VARCHAR(150), `kategori_bank_snapshot` VARCHAR(20), `nilai_preferensi` NUMERIC(8,4), `peringkat` INTEGER, `kategori_rekomendasi` VARCHAR(50), `rincian_matriks_json` JSONB, `created_at` TIMESTAMPTZ |
| `simulasi_investor` | `id` | `user_id` → `users(id)`, `rekomendasi_terbaik_id` → `alternatif_bank(id)` | `id` BIGINT, `user_id` BIGINT, `nama_skenario` VARCHAR(150), `filter_kategori_bank` VARCHAR(20), `filter_maks_setoran` NUMERIC(15,4), `rekomendasi_terbaik_id` BIGINT, `skor_terbaik` NUMERIC(8,4), `hasil_ringkasan_json` JSONB, `created_at` TIMESTAMPTZ, `updated_at` TIMESTAMPTZ |
| `simulasi_investor_bobot` | `id` | `simulasi_id` → `simulasi_investor(id)`, `kriteria_id` → `kriteria(id)` | `id` BIGINT, `simulasi_id` BIGINT, `kriteria_id` BIGINT, `bobot_kustom` NUMERIC(5,4), `created_at` TIMESTAMPTZ |
| `audit_logs` | `id` | `user_id` → `users(id)` | `id` BIGINT, `user_id` BIGINT, `aksi` VARCHAR(50), `nama_tabel` VARCHAR(100), `record_id` BIGINT, `data_lama_json` JSONB, `data_baru_json` JSONB, `ip_address` VARCHAR(64), `user_agent` TEXT, `created_at` TIMESTAMPTZ |

## Entity Relationship Diagram

```mermaid
erDiagram
    users ||--o{ nilai_alternatif : "updated_by"
    users ||--o{ evaluasi_saw : "dibuat_oleh"
    users ||--o{ simulasi_investor : "user_id"
    users ||--o{ audit_logs : "user_id"
    alternatif_bank ||--o{ nilai_alternatif : "alternatif_id"
    alternatif_bank ||--o{ evaluasi_saw_detail : "alternatif_id"
    alternatif_bank ||--o{ simulasi_investor : "rekomendasi_terbaik_id"
    kriteria ||--o{ nilai_alternatif : "kriteria_id"
    kriteria ||--o{ simulasi_investor_bobot : "kriteria_id"
    evaluasi_saw ||--o{ evaluasi_saw_detail : "evaluasi_id"
    simulasi_investor ||--o{ simulasi_investor_bobot : "simulasi_id"

    users {
        bigint id PK
        varchar_150 nama_lengkap
        varchar_255 email UK
        text password_hash
        varchar_20 role
        boolean is_active
        timestamptz last_login_at
        timestamptz created_at
        timestamptz updated_at
    }

    alternatif_bank {
        bigint id PK
        varchar_20 kode_alternatif
        varchar_150 nama_bank
        varchar_150 nama_produk
        varchar_20 kategori_bank
        boolean dijamin_lps
        text keterangan
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    kriteria {
        bigint id PK
        varchar_20 kode_kriteria
        varchar_150 nama_kriteria
        varchar_10 sifat
        numeric_5_4 bobot
        varchar_50 satuan
        text deskripsi
        integer urutan
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    nilai_alternatif {
        bigint id PK
        bigint alternatif_id FK
        bigint kriteria_id FK
        numeric_15_4 nilai
        varchar_255 sumber_data
        date tanggal_berlaku
        bigint updated_by FK
        timestamptz created_at
        timestamptz updated_at
    }

    evaluasi_saw {
        bigint id PK
        varchar_50 kode_evaluasi UK
        varchar_200 judul_evaluasi
        varchar_100 periode_evaluasi
        bigint dibuat_oleh FK
        jsonb bobot_snapshot_json
        jsonb nilai_ekstrem_json
        boolean is_latest
        text catatan
        timestamptz created_at
    }

    evaluasi_saw_detail {
        bigint id PK
        bigint evaluasi_id FK
        bigint alternatif_id FK
        varchar_20 kode_alternatif_snapshot
        varchar_150 nama_bank_snapshot
        varchar_20 kategori_bank_snapshot
        numeric_8_4 nilai_preferensi
        integer peringkat
        varchar_50 kategori_rekomendasi
        jsonb rincian_matriks_json
        timestamptz created_at
    }

    simulasi_investor {
        bigint id PK
        bigint user_id FK
        varchar_150 nama_skenario
        varchar_20 filter_kategori_bank
        numeric_15_4 filter_maks_setoran
        bigint rekomendasi_terbaik_id FK
        numeric_8_4 skor_terbaik
        jsonb hasil_ringkasan_json
        timestamptz created_at
        timestamptz updated_at
    }

    simulasi_investor_bobot {
        bigint id PK
        bigint simulasi_id FK
        bigint kriteria_id FK
        numeric_5_4 bobot_kustom
        timestamptz created_at
    }

    audit_logs {
        bigint id PK
        bigint user_id FK
        varchar_50 aksi
        varchar_100 nama_tabel
        bigint record_id
        jsonb data_lama_json
        jsonb data_baru_json
        varchar_64 ip_address
        text user_agent
        timestamptz created_at
    }
```
