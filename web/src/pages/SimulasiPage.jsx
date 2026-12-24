import React, { useEffect, useState, useCallback } from 'react';
import { apiRequest, badgeClassForKategori, roundHalfUp3 } from '../services/api';
import DisclaimerBanner from '../components/DisclaimerBanner';
import { PreferenceBarChart } from '../components/Charts';
import TiltCard from '../components/TiltCard';
import CountUpNumber from '../components/CountUpNumber';
import { EmptyState } from '../components/GamificationWidgets';
import AssistantTipCard from '../components/AssistantIllustration';
import { markUserMilestone, buildTopBankInsight } from '../utils/gamification';
import { useAuth } from '../context/AuthContext';

export default function SimulasiPage() {
  const { user, navigate } = useAuth();
  const [kriterias, setKriterias] = useState([]);
  const [weights, setWeights] = useState({});
  const [namaSkenario, setNamaSkenario] = useState('Skenario Investor Kustom');
  const [filterKategori, setFilterKategori] = useState('');
  const [filterMaksSetoran, setFilterMaksSetoran] = useState('');
  const [result, setResult] = useState(null);
  const [prevRanks, setPrevRanks] = useState({});
  const [celebrationMsg, setCelebrationMsg] = useState('');
  const [barsReady, setBarsReady] = useState(false);
  const [history, setHistory] = useState([]);
  const [disclaimer, setDisclaimer] = useState('');
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [loading, setLoading] = useState(true);
  const [computing, setComputing] = useState(false);
  const [saving, setSaving] = useState(false);

  const loadInitial = useCallback(async () => {
    setLoading(true);
    try {
      const [kritRes, histRes] = await Promise.all([
        apiRequest('/api/v1/kriteria?active_only=true'),
        apiRequest('/api/v1/simulasi'),
      ]);
      const krits = kritRes.data || [];
      setKriterias(krits);
      const wMap = {};
      krits.forEach((k) => {
        wMap[k.id] = Number(k.bobot).toFixed(4);
      });
      setWeights(wMap);
      setHistory(histRes.data || []);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadInitial();
  }, [loadInitial]);

  useEffect(() => {
    if (!result) return;
    setBarsReady(false);
    const id = requestAnimationFrame(() => {
      requestAnimationFrame(() => setBarsReady(true));
    });
    return () => cancelAnimationFrame(id);
  }, [result]);

  const totalBasisPoints = kriterias.reduce((acc, k) => {
    const val = parseFloat(weights[k.id] ?? 0);
    return acc + (Number.isFinite(val) ? Math.round(val * 10000) : 0);
  }, 0);
  const totalStr = (totalBasisPoints / 10000).toFixed(4);
  const isExactOne = totalBasisPoints === 10000;
  const hasInvalidWeight = kriterias.some((k) => {
    const v = parseFloat(weights[k.id] ?? 0);
    return !Number.isFinite(v) || v <= 0;
  });
  const meterColor = isExactOne
    ? 'var(--green)'
    : totalBasisPoints > 10000
    ? 'var(--red)'
    : 'var(--amber)';

  const autoBalanceToOne = () => {
    if (kriterias.length === 0) return;
    const rawVals = kriterias.map((k) => {
      const v = parseFloat(weights[k.id] ?? 0);
      return v > 0 ? v : 0.05;
    });
    const sum = rawVals.reduce((a, b) => a + b, 0);
    let running = 0;
    const next = {};
    kriterias.forEach((k, idx) => {
      if (idx === kriterias.length - 1) {
        const rem = Math.max(1, 10000 - running);
        next[k.id] = (rem / 10000).toFixed(4);
      } else {
        const bp = Math.max(1, Math.round((rawVals[idx] / sum) * 10000));
        running += bp;
        next[k.id] = (bp / 10000).toFixed(4);
      }
    });
    setWeights(next);
  };

  const applyPreset = (type) => {
    if (kriterias.length === 0) return;
    const next = {};
    if (type === 'yield') {
      // Pemburu Bunga Maksimal
      const mainWeight = kriterias.length === 2 ? 0.7 : 0.6;
      const rest = (1 - mainWeight) / Math.max(1, kriterias.length - 1);
      kriterias.forEach((k, i) => {
        next[k.id] = (i === 0 ? mainWeight : rest).toFixed(4);
      });
    } else if (type === 'modal') {
      // Si Santai & Aman: fokus setoran ringan + tenor fleksibel
      const target =
        kriterias.find((k) => k.kode_kriteria === 'C2' || k.sifat === 'cost') ||
        kriterias[Math.min(1, kriterias.length - 1)];
      const targetBp = kriterias.length === 2 ? 6500 : 5500;
      const otherCount = kriterias.length - 1;
      let usedBp = targetBp;
      kriterias.forEach((k) => {
        if (k.id === target.id) {
          next[k.id] = (targetBp / 10000).toFixed(4);
        } else {
          const share = Math.max(1, Math.floor((10000 - targetBp) / Math.max(1, otherCount)));
          next[k.id] = (share / 10000).toFixed(4);
          usedBp += share;
        }
      });
      const diff = 10000 - usedBp;
      if (diff !== 0) {
        const adjustCrit = kriterias.find((k) => k.id !== target.id) || target;
        const curBp = Math.round(parseFloat(next[adjustCrit.id]) * 10000);
        next[adjustCrit.id] = Math.max(0.0001, (curBp + diff) / 10000).toFixed(4);
      }
      setWeights(next);
      return;
    } else {
      // Keseimbangan Cerdas
      kriterias.forEach((k) => {
        next[k.id] = (1 / kriterias.length).toFixed(4);
      });
    }
    // Guarantee exact 1.0000
    let running = 0;
    kriterias.forEach((k, idx) => {
      if (idx === kriterias.length - 1) {
        next[k.id] = Math.max(0.0001, (10000 - running) / 10000).toFixed(4);
      } else {
        const bp = Math.max(1, Math.round(parseFloat(next[k.id] || 0) * 10000));
        running += bp;
        next[k.id] = (bp / 10000).toFixed(4);
      }
    });
    setWeights(next);
  };

  const buildPayload = () => ({
    nama_skenario: namaSkenario.trim(),
    filter_kategori_bank: filterKategori,
    filter_maks_setoran: filterMaksSetoran ? String(filterMaksSetoran) : null,
    bobot: kriterias.map((k) => ({
      kriteria_id: k.id,
      bobot: String(weights[k.id] ?? '0'),
    })),
  });

  const applyResultWithRankTracking = (nextComp) => {
    const prevTopId = result?.hasil?.[0]?.alternatif_id;
    const nextTop = nextComp?.hasil?.[0];
    if (result?.hasil) {
      const map = {};
      result.hasil.forEach((h) => {
        map[h.alternatif_id] = h.peringkat;
      });
      setPrevRanks(map);
      if (prevTopId && nextTop && prevTopId !== nextTop.alternatif_id) {
        const pct = Math.round(Number(nextTop.nilai_preferensi) * 100);
        setCelebrationMsg(
          `Juara baru ditemukan! ${nextTop.nama_bank} kini memimpin dengan kecocokan ${pct}% untuk prioritasmu.`
        );
      } else {
        setCelebrationMsg('');
      }
    }
    setResult(nextComp);
    if (user?.id) markUserMilestone(user.id, 'triedSimulation');
  };

  const validateBeforeRun = () => {
    if (kriterias.length < 2) {
      setError('Minimal diperlukan 2 kriteria aktif untuk menjalankan simulasi SAW.');
      return false;
    }
    if (hasInvalidWeight) {
      setError('Setiap kriteria harus memiliki bobot lebih dari 0.0000.');
      return false;
    }
    if (!isExactOne) {
      setError(
        `Total bobot kamu baru ${totalStr}. Geser slider sedikit lagi atau klik "Seimbangkan Otomatis ke 1.00" biar pas 1.0000.`
      );
      return false;
    }
    if (filterMaksSetoran !== '') {
      const maxSet = Number(filterMaksSetoran);
      if (!Number.isFinite(maxSet) || maxSet < 0.1 || maxSet > 100_000) {
        setError('Batas maksimal setoran harus antara 0,1 hingga 100.000 Juta Rupiah.');
        return false;
      }
    }
    return true;
  };

  const handleCompute = async () => {
    if (computing) return;
    setError('');
    setSuccess('');
    if (!validateBeforeRun()) return;
    setComputing(true);
    try {
      const res = await apiRequest('/api/v1/simulasi/hitung', {
        method: 'POST',
        body: JSON.stringify(buildPayload()),
      });
      applyResultWithRankTracking(res.data);
      setDisclaimer(res.disclaimer);
    } catch (err) {
      setError(err.message);
    } finally {
      setComputing(false);
    }
  };

  const handleSaveScenario = async () => {
    if (saving) return;
    setError('');
    setSuccess('');
    const trimmedNama = namaSkenario.trim();
    if (trimmedNama.length < 3 || trimmedNama.length > 150) {
      setError('Nama skenario harus terdiri dari 3–150 karakter.');
      return;
    }
    if (!validateBeforeRun()) return;
    setSaving(true);
    try {
      const res = await apiRequest('/api/v1/simulasi', {
        method: 'POST',
        body: JSON.stringify(buildPayload()),
      });
      applyResultWithRankTracking(res.computation);
      setSuccess(`Skenario "${namaSkenario.trim()}" tersimpan di riwayat pribadimu.`);
      const histRes = await apiRequest('/api/v1/simulasi');
      setHistory(histRes.data || []);
    } catch (err) {
      setError(err.message);
    } finally {
      setSaving(false);
    }
  };

  const loadSavedScenario = async (id) => {
    setError('');
    setCelebrationMsg('');
    try {
      const res = await apiRequest(`/api/v1/simulasi/${id}`);
      const sim = res.data;
      setNamaSkenario(sim.nama_skenario);
      setFilterKategori(sim.filter_kategori_bank || '');
      setFilterMaksSetoran(sim.filter_maks_setoran ? String(sim.filter_maks_setoran) : '');

      // Safe mapping: preserve weights for saved criteria & default new active criteria to 0.0000 without crash
      const savedMap = {};
      (sim.bobot_list || []).forEach((b) => {
        savedMap[b.kriteria_id] = Number(b.bobot_kustom).toFixed(4);
      });
      const wMap = {};
      let missingCriteria = false;
      kriterias.forEach((k) => {
        if (savedMap[k.id] !== undefined) {
          wMap[k.id] = savedMap[k.id];
        } else {
          wMap[k.id] = '0.0500';
          missingCriteria = true;
        }
      });
      setWeights(wMap);
      if (missingCriteria) {
        setSuccess('Skenario lama dimuat! Ada kriteria baru sejak skenario ini dibuat, jadi klik "Seimbangkan Otomatis ke 1.00" sebelum hitung ulang.');
      }

      const parsed = typeof sim.hasil_ringkasan_json === 'string'
        ? JSON.parse(sim.hasil_ringkasan_json)
        : sim.hasil_ringkasan_json;
      applyResultWithRankTracking(parsed);
    } catch (err) {
      setError(err.message);
    }
  };

  const deleteScenario = async (id) => {
    if (!window.confirm('Hapus simulasi tersimpan ini?')) return;
    try {
      await apiRequest(`/api/v1/simulasi/${id}`, { method: 'DELETE' });
      setHistory((prev) => prev.filter((item) => item.id !== id));
    } catch (err) {
      setError(err.message);
    }
  };

  if (loading) return <div className="card">Menyiapkan ruang simulasi investor...</div>;

  const topResult = result?.hasil?.[0];
  const topMatchPct = topResult ? Math.round(Number(topResult.nilai_preferensi) * 100) : 0;

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-header-title">Simulasi Bobot Investor</h1>
          <p className="page-header-sub">
            Uji bobot prioritasmu dan filter modal deposito secara real-time tanpa mengubah data resmi.
          </p>
        </div>
        <div className="page-header-actions">
          <button type="button" className="btn btn-outline" onClick={autoBalanceToOne}>
            Seimbangkan Otomatis ke 1.00
          </button>
        </div>
      </div>

      <AssistantTipCard
        title="Tips Simulasi Cepat"
        message="Setiap kriteria menunjukkan tingkat kepentinganmu. Jika total bobot kurang atau lebih dari 1.0000, tekan tombol Seimbangkan Otomatis ke 1.00 di kanan atas agar langsung proporsional."
        size={60}
      />

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="grid-2">
        <div className="card">
          <div className="card-header">
            <div>
              <h3 className="card-title">Atur Prioritasmu Sendiri</h3>
              <div style={{ fontSize: '0.82rem', color: 'var(--text-muted)', marginTop: 2 }}>
                Pilih profil cepat atau geser slider di bawah.
              </div>
            </div>
          </div>

          <div className="preset-grid">
            <button type="button" className="preset-btn" onClick={() => applyPreset('modal')}>
              <strong>Si Santai &amp; Aman</strong>
              <span>Setoran awal ringan &amp; fleksibel</span>
            </button>
            <button type="button" className="preset-btn" onClick={() => applyPreset('yield')}>
              <strong>Pemburu Bunga Maksimal</strong>
              <span>Kejar imbal hasil tahunan tertinggi</span>
            </button>
            <button type="button" className="preset-btn" onClick={() => applyPreset('balanced')}>
              <strong>Keseimbangan Cerdas</strong>
              <span>Porsi seimbang di semua kriteria</span>
            </button>
          </div>

          <div className={`weight-meter ${isExactOne ? 'is-valid' : ''}`}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span>Total Bobot Kustom: <strong className="tabular-nums">{totalStr}</strong> / 1.0000</span>
              <span className={`badge ${isExactOne ? 'badge-emerald' : totalBasisPoints > 10000 ? 'badge-red' : 'badge-amber'}`}>
                {isExactOne ? 'Pas 1.0000 (Siap)' : totalBasisPoints > 10000 ? 'Kelebihan' : 'Masih kurang'}
              </span>
            </div>
            <div className="meter-bar-bg">
              <div
                className="meter-bar-fill"
                style={{
                  width: `${Math.min(100, (totalBasisPoints / 10000) * 100)}%`,
                  background: meterColor,
                }}
              />
            </div>
          </div>

          {kriterias.map((k) => {
            const val = Number(weights[k.id] ?? 0);
            return (
              <div key={k.id} className="form-group">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <label className="form-label">
                    {k.kode_kriteria}: {k.nama_kriteria} ({k.sifat})
                  </label>
                  <input
                    type="number"
                    step="0.0001"
                    min="0.0001"
                    max="1"
                    className="form-control tabular-nums"
                    style={{ width: 108 }}
                    value={weights[k.id] ?? ''}
                    onChange={(e) => setWeights({ ...weights, [k.id]: e.target.value })}
                  />
                </div>
                <input
                  type="range"
                  className="range-slider"
                  min="0.01"
                  max="0.98"
                  step="0.01"
                  value={Number.isFinite(val) ? val : 0.1}
                  onChange={(e) =>
                    setWeights({ ...weights, [k.id]: Number(e.target.value).toFixed(4) })
                  }
                />
              </div>
            );
          })}

          <div className="form-grid" style={{ marginTop: 12 }}>
            <div className="form-group">
              <label className="form-label">Filter Kategori Bank</label>
              <select
                className="form-control"
                value={filterKategori}
                onChange={(e) => setFilterKategori(e.target.value)}
              >
                <option value="">Semua Kategori</option>
                <option value="konvensional">Konvensional</option>
                <option value="syariah">Syariah</option>
                <option value="digital">Digital</option>
              </select>
            </div>
            <div className="form-group">
              <label className="form-label">Maks. Setoran Minimum (Juta Rp)</label>
              <input
                type="number"
                step="any"
                min="0.1"
                max="100000"
                className="form-control tabular-nums"
                placeholder="0.1 – 100000 (kosong = semua)"
                value={filterMaksSetoran}
                onChange={(e) => setFilterMaksSetoran(e.target.value)}
              />
            </div>
          </div>

          <div className="form-group">
            <label className="form-label">Nama Skenario (untuk Simpan Riwayat)</label>
            <input
              className="form-control"
              value={namaSkenario}
              onChange={(e) => setNamaSkenario(e.target.value)}
              minLength={3}
              maxLength={150}
              placeholder="Misal: Fokus Bunga Tinggi Q4"
            />
          </div>

          <div className="btn-group">
            <button
              type="button"
              className="btn btn-primary"
              disabled={!isExactOne || hasInvalidWeight || computing}
              onClick={handleCompute}
            >
              {computing ? 'Menghitung...' : 'Hitung Simulasi SAW'}
            </button>
            <button
              type="button"
              className="btn btn-dark"
              disabled={!isExactOne || hasInvalidWeight || !namaSkenario.trim() || saving}
              onClick={handleSaveScenario}
            >
              {saving ? 'Menyimpan...' : 'Simpan Skenario Saya'}
            </button>
          </div>
        </div>

        <div className="card">
          <div className="card-header">
            <h3 className="card-title">Riwayat Simulasi Pribadi</h3>
            <span className="badge badge-navy">{history.length} Skenario</span>
          </div>
          {history.length === 0 ? (
            <EmptyState
              title="Belum ada skenario yang kamu simpan"
              description="Coba geser slider bobot di sebelah kiri lalu simpan skenario favoritmu agar mudah dibandingkan kapan saja."
              actionLabel="Hitung Simulasi Pertama"
              onAction={handleCompute}
            />
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Skenario</th>
                    <th className="text-right">Skor Terbaik</th>
                    <th className="text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {history.map((s) => (
                    <tr key={s.id}>
                      <td>
                        <strong>{s.nama_skenario}</strong>
                        <div style={{ fontSize: '0.74rem', color: 'var(--text-muted)' }}>
                          {new Date(s.created_at).toLocaleString('id-ID')}
                        </div>
                      </td>
                      <td className="text-right"><strong>{roundHalfUp3(s.skor_terbaik)}</strong></td>
                      <td className="text-right">
                        <div className="btn-group" style={{ justifyContent: 'flex-end' }}>
                          <button className="btn btn-outline btn-sm" onClick={() => loadSavedScenario(s.id)}>
                            Muat
                          </button>
                          <a
                            className="btn btn-outline btn-sm"
                            href={`/api/v1/export/simulasi/${s.id}/pdf`}
                            target="_blank"
                            rel="noreferrer"
                          >
                            PDF
                          </a>
                          <button className="btn btn-danger btn-sm" onClick={() => deleteScenario(s.id)}>
                            Hapus
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>

      {result && (
        <div className="animate-page">
          {celebrationMsg && (
            <div className="celebration-banner" role="status">
              {celebrationMsg}
            </div>
          )}

          <div className="podium-grid">
            {(result.hasil || []).slice(0, 3).map((item, idx) => (
              <TiltCard
                key={item.alternatif_id}
                className={`podium-card stagger-item ${item.peringkat === 1 ? 'rank-1' : ''}`}
                style={{ animationDelay: `${idx * 65}ms` }}
              >
                <div className="podium-top">
                  <span className="podium-rank-pill">Simulasi #{item.peringkat}</span>
                  <span className={badgeClassForKategori(item.kategori_rekomendasi)}>
                    {item.kategori_rekomendasi}
                  </span>
                </div>
                <h4 className="podium-bank">{item.kode_alternatif}: {item.nama_bank}</h4>
                <div className="podium-meta">
                  {item.peringkat === 1
                    ? `Paling pas buat prioritasmu (${topMatchPct}% match)`
                    : `Kategori: ${item.kategori_bank}`}
                </div>
                <div className="podium-score-row">
                  <span style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 600 }}>Skor Simulasi (Vi)</span>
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
              <h3 className="card-title">Visualisasi Skor Simulasi (Vi)</h3>
              <button type="button" className="btn btn-outline btn-sm" onClick={() => navigate('/perbandingan')}>
                Cek Proyeksi Bunga &rarr;
              </button>
            </div>
            <PreferenceBarChart items={result.hasil || []} />
          </div>

          <div className="card">
            <div className="card-header">
              <h3 className="card-title">Hasil Simulasi, Kontribusi Kriteria &amp; Delta Peringkat</h3>
            </div>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th className="text-center">Rank</th>
                    <th className="text-center">Delta vs Resmi / Perubahan</th>
                    <th>Bank</th>
                    {(result.kriteria || []).map((k) => (
                      <th key={k.id} className="text-right">{k.kode_kriteria} (W&times;R)</th>
                    ))}
                    <th className="text-right">Skor Vi</th>
                    <th>Rekomendasi</th>
                  </tr>
                </thead>
                <tbody>
                  {(result.hasil || []).map((row) => {
                    const delta = row.delta_peringkat;
                    const localPrev = prevRanks[row.alternatif_id];
                    const localShift = localPrev ? localPrev - row.peringkat : 0;
                    return (
                      <tr key={row.alternatif_id}>
                        <td className="text-center"><strong>#{row.peringkat}</strong></td>
                        <td className="text-center">
                          {delta !== undefined && delta !== null ? (
                            delta > 0 ? (
                              <span key={`${row.alternatif_id}-${row.peringkat}`} className="badge badge-emerald rank-delta-pop">
                                &#8593; +{delta} (Resmi #{row.peringkat_resmi})
                              </span>
                            ) : delta < 0 ? (
                              <span key={`${row.alternatif_id}-${row.peringkat}`} className="badge badge-red rank-delta-pop">
                                &#8595; {delta} (Resmi #{row.peringkat_resmi})
                              </span>
                            ) : (
                              <span className="badge badge-navy">= Resmi #{row.peringkat_resmi}</span>
                            )
                          ) : localShift !== 0 ? (
                            <span
                              key={`${row.alternatif_id}-${row.peringkat}`}
                              className={`badge rank-delta-pop ${localShift > 0 ? 'badge-emerald' : 'badge-red'}`}
                            >
                              {localShift > 0 ? `↑ +${localShift}` : `↓ ${localShift}`}
                            </span>
                          ) : (
                            <span className="badge badge-navy">Belum ada resmi</span>
                          )}
                        </td>
                        <td>
                          <strong>{row.kode_alternatif}</strong>: {row.nama_bank}
                          <div style={{ fontSize: '0.74rem', color: 'var(--text-muted)', textTransform: 'capitalize' }}>
                            {row.kategori_bank}
                          </div>
                        </td>
                        {(row.rincian || []).map((r) => {
                          const maxW = Number(r.bobot) || 1;
                          const pct = Math.min(100, (Number(r.kontribusi) / maxW) * 100);
                          return (
                            <td key={r.kriteria_id} className="text-right contrib-cell">
                              <div>{r.kontribusi_display}</div>
                              <div className="contrib-track">
                                <div
                                  className={`contrib-fill ${row.peringkat === 1 ? 'is-top' : ''}`}
                                  style={{ width: barsReady ? `${pct}%` : '0%' }}
                                />
                              </div>
                            </td>
                          );
                        })}
                        <td className="text-right"><strong>{row.nilai_preferensi_display}</strong></td>
                        <td>
                          <span className={badgeClassForKategori(row.kategori_rekomendasi)}>
                            {row.kategori_rekomendasi}
                          </span>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
            <DisclaimerBanner text={disclaimer} />
          </div>
        </div>
      )}
    </div>
  );
}
