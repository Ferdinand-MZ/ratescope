import React from 'react';

const DEFAULT_TEXT =
  'Disclaimer Resmi OJK & LPS: Hasil perhitungan SPK metode Simple Additive Weighting (SAW) bersifat informatif sebagai alat bantu pengambilan keputusan investasi dan bukan merupakan nasihat keuangan atau jaminan imbal hasil. Pastikan bank pilihan Anda terdaftar dan diawasi oleh Otoritas Jasa Keuangan (OJK) serta merupakan peserta penjaminan Lembaga Penjamin Simpanan (LPS) sesuai ketentuan batas maksimal saldo dan tingkat bunga penjaminan yang berlaku.';

export default function DisclaimerBanner({ text }) {
  return (
    <div className="disclaimer-box" role="note" aria-label="Disclaimer Resmi OJK dan LPS">
      <strong>Catatan Kepatuhan OJK &amp; LPS:</strong> {text || DEFAULT_TEXT}
    </div>
  );
}
