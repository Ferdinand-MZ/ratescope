-- Data Awal Referensi SPK Pemilihan Deposito Bank (Metode SAW)

-- Kriteria (C1, C2, C3) dengan total bobot = 1.0000
INSERT INTO kriteria (kode_kriteria, nama_kriteria, sifat, bobot, satuan, deskripsi, urutan, is_active)
SELECT 'C1', 'Suku Bunga', 'benefit', 0.4000, '% p.a.', 'Tingkat suku bunga tahunan deposito berjangka sebelum pajak', 1, TRUE
WHERE NOT EXISTS (SELECT 1 FROM kriteria WHERE kode_kriteria = 'C1' AND deleted_at IS NULL);

INSERT INTO kriteria (kode_kriteria, nama_kriteria, sifat, bobot, satuan, deskripsi, urutan, is_active)
SELECT 'C2', 'Setoran Minimum', 'cost', 0.3000, 'Juta Rupiah', 'Nominal setoran awal minimum untuk pembukaan deposito', 2, TRUE
WHERE NOT EXISTS (SELECT 1 FROM kriteria WHERE kode_kriteria = 'C2' AND deleted_at IS NULL);

INSERT INTO kriteria (kode_kriteria, nama_kriteria, sifat, bobot, satuan, deskripsi, urutan, is_active)
SELECT 'C3', 'Tenor Maksimal', 'benefit', 0.3000, 'Bulan', 'Jangka waktu penempatan deposito maksimal yang tersedia', 3, TRUE
WHERE NOT EXISTS (SELECT 1 FROM kriteria WHERE kode_kriteria = 'C3' AND deleted_at IS NULL);

-- Alternatif Bank (A1, A2, A3)
INSERT INTO alternatif_bank (kode_alternatif, nama_bank, nama_produk, kategori_bank, dijamin_lps, keterangan, is_active)
SELECT 'A1', 'Bank BCA', 'Deposito Berjangka BCA', 'konvensional', TRUE, 'Deposito berjangka konvensional Bank Central Asia', TRUE
WHERE NOT EXISTS (SELECT 1 FROM alternatif_bank WHERE kode_alternatif = 'A1' AND deleted_at IS NULL);

INSERT INTO alternatif_bank (kode_alternatif, nama_bank, nama_produk, kategori_bank, dijamin_lps, keterangan, is_active)
SELECT 'A2', 'Bank Mandiri', 'Mandiri Deposito Rupiah', 'konvensional', TRUE, 'Deposito berjangka konvensional Bank Mandiri', TRUE
WHERE NOT EXISTS (SELECT 1 FROM alternatif_bank WHERE kode_alternatif = 'A2' AND deleted_at IS NULL);

INSERT INTO alternatif_bank (kode_alternatif, nama_bank, nama_produk, kategori_bank, dijamin_lps, keterangan, is_active)
SELECT 'A3', 'Bank CIMB Niaga', 'Deposito Berjangka OCTO', 'konvensional', TRUE, 'Deposito berjangka Bank CIMB Niaga dengan setoran terjangkau', TRUE
WHERE NOT EXISTS (SELECT 1 FROM alternatif_bank WHERE kode_alternatif = 'A3' AND deleted_at IS NULL);

-- Matriks Keputusan X:
-- A1 Bank BCA: C1 = 4.75, C2 = 8.00, C3 = 12
-- A2 Bank Mandiri: C1 = 5.00, C2 = 5.00, C3 = 6
-- A3 Bank CIMB Niaga: C1 = 4.50, C2 = 2.00, C3 = 12
INSERT INTO nilai_alternatif (alternatif_id, kriteria_id, nilai, sumber_data, tanggal_berlaku)
SELECT a.id, k.id, v.nilai, 'Data Referensi Resmi Bank', CURRENT_DATE
FROM (VALUES
    ('A1', 'C1', 4.7500),
    ('A1', 'C2', 8.0000),
    ('A1', 'C3', 12.0000),
    ('A2', 'C1', 5.0000),
    ('A2', 'C2', 5.0000),
    ('A2', 'C3', 6.0000),
    ('A3', 'C1', 4.5000),
    ('A3', 'C2', 2.0000),
    ('A3', 'C3', 12.0000)
) AS v(kode_alt, kode_krit, nilai)
JOIN alternatif_bank a ON a.kode_alternatif = v.kode_alt AND a.deleted_at IS NULL
JOIN kriteria k ON k.kode_kriteria = v.kode_krit AND k.deleted_at IS NULL
ON CONFLICT (alternatif_id, kriteria_id) DO NOTHING;
