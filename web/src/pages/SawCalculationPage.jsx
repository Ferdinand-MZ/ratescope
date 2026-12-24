import React, { useEffect, useState, useCallback } from 'react';
import { apiRequest, badgeClassForKategori } from '../services/api';
import DisclaimerBanner from '../components/DisclaimerBanner';
import TiltCard from '../components/TiltCard';
import CountUpNumber from '../components/CountUpNumber';
import { markUserMilestone, buildTopBankInsight } from '../utils/gamification';
import { useAuth } from '../context/AuthContext';

const STEPS = [
  { id: 1, label: 'Matriks X & Ekstrem' },
  { id: 2, label: 'Normalisasi (Rij)' },
  { id: 3, label: 'Kontribusi (W×R)' },
  { id: 4, label: 'Peringkat Akhir (Vi)' },
];

export default function SawCalculationPage() {
  const { user, navigate } = useAuth();
  const [preview, setPreview] = useState(null);
  const [disclaimer, setDisclaimer] = useState('');
  const [activeStep, setActiveStep] = useState(1);
  const [barsReady, setBarsReady] = useState(false);
  const [judul, setJudul] = useState('Evaluasi Pemilihan Deposito Bank Terbaik');
  const [periode, setPeriode] = useState('Desember 2026');
  const [catatan, setCatatan] = useState('');
  const [loading, setLoading] = useState(true);
  const [publishing, setPublishing] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const loadPreview = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const res = await apiRequest('/api/v1/saw/preview');
      setPreview(res.data);
      setDisclaimer(res.disclaimer);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadPreview();
  }, [loadPreview]);

  useEffect(() => {
    setBarsReady(false);
    const id = requestAnimationFrame(() => {
      requestAnimationFrame(() => setBarsReady(true));
    });
    return () => cancelAnimationFrame(id);
  }, [activeStep, preview]);

  const handlePublish = async (e) => {
    e.preventDefault();
    if (publishing) return;
    setError('');
    setSuccess('');
    setPublishing(true);
    try {
      const res = await apiRequest('/api/v1/saw/publish', {
        method: 'POST',
        body: JSON.stringify({
          judul_evaluasi: judul,
          periode_evaluasi: periode,
          catatan,
        }),
      });
      if (user?.id) markUserMilestone(user.id, 'publishedSaw');
      setSuccess(`Evaluasi resmi RateScope berhasil dipublikasikan (${res.data?.kode_evaluasi}).`);
    } catch (err) {
      setError(err.message);
    } finally {
      setPublishing(false);
    }
  };

  if (loading) return <div className="card">Menghitung pratinjau SAW RateScope...</div>;

  const hasil = preview?.hasil || [];

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-header-title">Perhitungan &amp; Publikasi SAW</h1>
          <p className="page-header-sub">
            Telusuri tahapan normalisasi hingga skor akhir Vi sebelum membekukan snapshot resmi.
          </p>
        </div>
        {preview && (
          <div className="page-header-actions">
            <span className="badge badge-emerald tabular-nums">
              Total Bobot: {Number(preview.total_bobot).toFixed(4)}
            </span>
          </div>
        )}
      </div>

      {error && (
        <div className="alert alert-error">
          <div>{error}</div>
          {!preview && (
            <div className="btn-group" style={{ marginTop: 10 }}>
              <button type="button" className="btn btn-outline btn-sm" onClick={() => navigate('/kriteria')}>
                Sesuaikan Bobot Kriteria
              </button>
              <button type="button" className="btn btn-primary btn-sm" onClick={() => navigate('/matriks')}>
                Lengkapi Matriks Keputusan X
              </button>
            </div>
          )}
        </div>
      )}
      {success && <div className="alert alert-success">{success}</div>}

      {preview && (
        <>
          <div className="stepper-bar" role="tablist" aria-label="Tahapan perhitungan SAW">
            {STEPS.map((st) => (
              <button
                key={st.id}
                type="button"
                role="tab"
                aria-selected={activeStep === st.id}
                className={`step-pill ${activeStep === st.id ? 'active' : ''}`}
                onClick={() => setActiveStep(st.id)}
              >
                <span className="step-num">{st.id}</span>
                <span>{st.label}</span>
              </button>
            ))}
          </div>

          {activeStep === 1 && (
            <div className="card animate-page">
              <div className="card-header">
                <h3 className="card-title">Tahap 1: Bobot Kriteria (W), Matriks X, &amp; Nilai Ekstrem</h3>
                <span className="badge badge-emerald tabular-nums">
                  Total Bobot: {Number(preview.total_bobot).toFixed(4)}
                </span>
              </div>
              <div className="table-wrap" style={{ marginBottom: 18 }}>
                <table>
                  <thead>
                    <tr>
                      <th>Kode</th>
                      <th>Nama Kriteria</th>
                      <th>Sifat</th>
                      <th>Satuan</th>
                      <th className="text-right">Bobot (W)</th>
                      <th className="text-right">Nilai Ekstrem</th>
                    </tr>
                  </thead>
                  <tbody>
                    {(preview.nilai_ekstrem || []).map((ek) => (
                      <tr key={ek.kriteria_id}>
                        <td><strong>{ek.kode_kriteria}</strong></td>
                        <td>{ek.nama_kriteria}</td>
                        <td>
                          <span className={`badge ${ek.sifat === 'benefit' ? 'badge-emerald' : 'badge-amber'}`}>
                            {ek.sifat}
                          </span>
                        </td>
                        <td>{ek.satuan}</td>
                        <td className="text-right">{Number(ek.bobot).toFixed(4)}</td>
                        <td className="text-right">
                          <strong>{ek.tipe_ekstrem.toUpperCase()}: {Number(ek.nilai_ekstrem).toFixed(2)}</strong>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Alternatif</th>
                      {(preview.kriteria || []).map((k) => (
                        <th key={k.id} className="text-right">{k.kode_kriteria} ({k.satuan})</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {hasil.map((row) => (
                      <tr key={row.alternatif_id}>
                        <td><strong>{row.kode_alternatif}</strong>: {row.nama_bank}</td>
                        {row.rincian.map((r) => (
                          <td key={r.kriteria_id} className="text-right">{Number(r.nilai_aktual).toFixed(2)}</td>
                        ))}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <div style={{ marginTop: 16, display: 'flex', justifyContent: 'flex-end' }}>
                <button type="button" className="btn btn-primary" onClick={() => setActiveStep(2)}>
                  Lanjut ke Normalisasi (Rij) &rarr;
                </button>
              </div>
            </div>
          )}

          {activeStep === 2 && (
            <div className="card animate-page">
              <div className="card-header">
                <h3 className="card-title">Tahap 2: Matriks Normalisasi (Rij)</h3>
                <span className="badge badge-navy">Benefit: Xij / Max | Cost: Min / Xij</span>
              </div>
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Alternatif</th>
                      {(preview.kriteria || []).map((k) => (
                        <th key={k.id} className="text-right">{k.kode_kriteria} (Rij)</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {hasil.map((row) => (
                      <tr key={row.alternatif_id}>
                        <td><strong>{row.kode_alternatif}</strong>: {row.nama_bank}</td>
                        {row.rincian.map((r) => (
                          <td key={r.kriteria_id} className="text-right contrib-cell">
                            <div><strong>{r.rij_display}</strong></div>
                            <div className="contrib-track">
                              <div
                                className="contrib-fill is-top"
                                style={{
                                  width: barsReady ? `${Math.min(100, Number(r.rij) * 100)}%` : '0%',
                                }}
                              />
                            </div>
                          </td>
                        ))}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <div style={{ marginTop: 16, display: 'flex', justifyContent: 'space-between' }}>
                <button type="button" className="btn btn-outline" onClick={() => setActiveStep(1)}>
                  &larr; Kembali
                </button>
                <button type="button" className="btn btn-primary" onClick={() => setActiveStep(3)}>
                  Lanjut ke Kontribusi W&times;R &rarr;
                </button>
              </div>
            </div>
          )}

          {activeStep === 3 && (
            <div className="card animate-page">
              <div className="card-header">
                <h3 className="card-title">Tahap 3: Kontribusi Terbobot (Wj &times; Rij) per Kriteria</h3>
                <span className="badge badge-accent">Proporsi kontribusi terhadap skor Vi</span>
              </div>
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Alternatif</th>
                      {(preview.kriteria || []).map((k) => (
                        <th key={k.id} className="text-right">
                          {k.kode_kriteria} (W={Number(k.bobot).toFixed(2)})
                        </th>
                      ))}
                      <th className="text-right">Total Vi</th>
                    </tr>
                  </thead>
                  <tbody>
                    {hasil.map((row) => (
                      <tr key={row.alternatif_id}>
                        <td><strong>{row.kode_alternatif}</strong>: {row.nama_bank}</td>
                        {row.rincian.map((r) => {
                          const maxPossible = Number(r.bobot) || 1;
                          const pct = Math.min(100, (Number(r.kontribusi) / maxPossible) * 100);
                          return (
                            <td key={r.kriteria_id} className="text-right contrib-cell">
                              <div><strong>{r.kontribusi_display}</strong></div>
                              <div className="contrib-track" title={`Kontribusi ${r.kontribusi_display} dari maks ${maxPossible.toFixed(2)}`}>
                                <div
                                  className={`contrib-fill ${row.peringkat === 1 ? 'is-top' : ''}`}
                                  style={{ width: barsReady ? `${pct}%` : '0%' }}
                                />
                              </div>
                            </td>
                          );
                        })}
                        <td className="text-right"><strong>{row.nilai_preferensi_display}</strong></td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <div style={{ marginTop: 16, display: 'flex', justifyContent: 'space-between' }}>
                <button type="button" className="btn btn-outline" onClick={() => setActiveStep(2)}>
                  &larr; Kembali
                </button>
                <button type="button" className="btn btn-primary" onClick={() => setActiveStep(4)}>
                  Lihat Peringkat Akhir (Vi) &rarr;
                </button>
              </div>
            </div>
          )}

          {activeStep === 4 && (
            <div className="animate-page">
              <div className="podium-grid">
                {hasil.slice(0, 3).map((item, idx) => (
                  <TiltCard
                    key={item.alternatif_id}
                    className={`podium-card stagger-item ${item.peringkat === 1 ? 'rank-1' : ''}`}
                    style={{ animationDelay: `${idx * 65}ms` }}
                  >
                    <div className="podium-top">
                      <span className="podium-rank-pill">Peringkat #{item.peringkat}</span>
                      <span className={badgeClassForKategori(item.kategori_rekomendasi)}>
                        {item.kategori_rekomendasi}
                      </span>
                    </div>
                    <h4 className="podium-bank">{item.kode_alternatif}: {item.nama_bank}</h4>
                    <div className="podium-meta">{item.kategori_bank}</div>
                    <div className="podium-score-row">
                      <span style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 600 }}>Skor Akhir (Vi)</span>
                      <div className="podium-score">
                        <CountUpNumber value={item.nilai_preferensi_display} decimals={3} />
                      </div>
                    </div>
                    {item.peringkat === 1 && (
                      <div className="insight-line">{buildTopBankInsight(item)}</div>
                    )}
                  </TiltCard>
                ))}
              </div>

              <div className="card">
                <div className="card-header">
                  <h3 className="card-title">Tahap 4: Peringkat Akhir &amp; Kontribusi Lengkap</h3>
                  <button type="button" className="btn btn-outline btn-sm" onClick={() => setActiveStep(3)}>
                    &larr; Kembali ke Kontribusi
                  </button>
                </div>
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th className="text-center">Peringkat</th>
                        <th>Kode</th>
                        <th>Nama Bank</th>
                        {(preview.kriteria || []).map((k) => (
                          <th key={k.id} className="text-right">{k.kode_kriteria} (W&times;R)</th>
                        ))}
                        <th className="text-right">Skor Vi (3 Desimal)</th>
                        <th>Kategori Rekomendasi</th>
                      </tr>
                    </thead>
                    <tbody>
                      {hasil.map((row) => (
                        <tr key={row.alternatif_id}>
                          <td className="text-center"><strong>#{row.peringkat}</strong></td>
                          <td>{row.kode_alternatif}</td>
                          <td><strong>{row.nama_bank}</strong></td>
                          {row.rincian.map((r) => (
                            <td key={r.kriteria_id} className="text-right">{r.kontribusi_display}</td>
                          ))}
                          <td className="text-right">
                            <strong style={{ fontSize: '1rem', color: row.peringkat === 1 ? 'var(--green)' : 'var(--text)' }}>
                              {row.nilai_preferensi_display}
                            </strong>
                          </td>
                          <td>
                            <span className={badgeClassForKategori(row.kategori_rekomendasi)}>
                              {row.kategori_rekomendasi}
                            </span>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                <DisclaimerBanner text={disclaimer} />
              </div>
            </div>
          )}

          <div className="card">
            <div className="card-header">
              <h3 className="card-title">Publikasikan Evaluasi SAW Resmi (Snapshot Kekal)</h3>
            </div>
            <form onSubmit={handlePublish}>
              <div className="form-grid">
                <div className="form-group">
                  <label className="form-label">Judul Evaluasi Resmi</label>
                  <input
                    className="form-control"
                    value={judul}
                    onChange={(e) => setJudul(e.target.value)}
                    required
                    minLength={5}
                    maxLength={200}
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">Periode Evaluasi</label>
                  <input
                    className="form-control"
                    value={periode}
                    onChange={(e) => setPeriode(e.target.value)}
                    required
                    minLength={3}
                    maxLength={100}
                  />
                </div>
              </div>
              <div className="form-group">
                <label className="form-label">Catatan Analis</label>
                <input
                  className="form-control"
                  value={catatan}
                  onChange={(e) => setCatatan(e.target.value)}
                  maxLength={1000}
                  placeholder="Catatan metodologi atau kondisi pasar suku bunga"
                />
              </div>
              <button type="submit" className="btn btn-primary" disabled={publishing}>
                {publishing ? 'Mempublikasikan...' : 'Publikasikan Evaluasi Resmi'}
              </button>
            </form>
          </div>
        </>
      )}
    </div>
  );
}
