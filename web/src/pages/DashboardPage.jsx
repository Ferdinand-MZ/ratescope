import React, { useEffect, useState } from 'react';
import { apiRequest, badgeClassForKategori, roundHalfUp3 } from '../services/api';
import { PreferenceBarChart, NormalizedRadarChart } from '../components/Charts';
import DisclaimerBanner from '../components/DisclaimerBanner';
import TiltCard from '../components/TiltCard';
import CountUpNumber from '../components/CountUpNumber';
import { ProgressRing, EmptyState } from '../components/GamificationWidgets';
import AssistantTipCard from '../components/AssistantIllustration';
import {
  getUserProgress,
  markUserMilestone,
  getTimeGreeting,
  computeReadinessAndBadges,
  buildTopBankInsight,
} from '../utils/gamification';
import { useAuth } from '../context/AuthContext';

export default function DashboardPage() {
  const { user, navigate } = useAuth();
  const [data, setData] = useState(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const [progress, setProgress] = useState(() => getUserProgress(user?.id));

  useEffect(() => {
    let active = true;
    apiRequest('/api/v1/dashboard')
      .then((res) => {
        if (!active) return;
        setData(res);
        if (res?.latest_evaluasi && user?.id) {
          markUserMilestone(user.id, 'viewedOfficial');
        }
        setProgress(getUserProgress(user?.id));
      })
      .catch((err) => {
        if (active) setError(err.message);
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [user?.id]);

  if (loading) return <div className="card">Menyiapkan ringkasan deposito terbaik untukmu...</div>;
  if (error) return <div className="alert alert-error">{error}</div>;

  const latest = data?.latest_evaluasi;
  const chartItems = latest?.details?.length
    ? latest.details.map((d) => ({
        kode_alternatif: d.kode_alternatif_snapshot,
        nama_bank: d.nama_bank_snapshot,
        kategori_bank: d.kategori_bank_snapshot,
        nilai_preferensi: d.nilai_preferensi,
        nilai_preferensi_display: roundHalfUp3(d.nilai_preferensi),
        peringkat: d.peringkat,
        kategori_rekomendasi: d.kategori_rekomendasi,
        rincian: typeof d.rincian_matriks_json === 'string'
          ? JSON.parse(d.rincian_matriks_json)
          : d.rincian_matriks_json || [],
      }))
    : data?.live_saw?.hasil || [];

  const podiumItems = chartItems.slice(0, 3);
  const topBank = chartItems[0];
  const readiness = computeReadinessAndBadges({ user, dash: data, progress });
  const greeting = getTimeGreeting(user?.nama_lengkap);
  const contextLine = topBank
    ? `Ada ${data?.total_alternatif ?? 0} bank aktif siap dibandingkan hari ini, dan ${topBank.nama_bank} memimpin skor SAW (${topBank.nilai_preferensi_display}).`
    : `Saat ini ada ${data?.total_alternatif ?? 0} bank aktif dan ${data?.total_kriteria ?? 0} kriteria terdaftar di RateScope.`;

  const topInsight = buildTopBankInsight(topBank);

  return (
    <div>
      <div className="page-header stagger-item">
        <div>
          <h1 className="page-header-title">{greeting}</h1>
          <p className="page-header-sub">{contextLine}</p>
        </div>
        <div className="page-header-actions">
          <button className="btn btn-outline" onClick={() => navigate('/simulasi')}>
            Simulasi Bobot
          </button>
          <button className="btn btn-primary" onClick={() => navigate('/perbandingan')}>
            Bandingkan &amp; Hitung Bunga
          </button>
        </div>
      </div>

      {data?.live_saw_error && (user?.role === 'admin' || user?.role === 'analis') && (
        <div
          className="alert alert-warning"
          style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 12, flexWrap: 'wrap' }}
        >
          <span>
            Pratinjau SAW perlu penyesuaian data master: {data.live_saw_error}.
          </span>
          <div className="btn-group">
            <button className="btn btn-outline btn-sm" onClick={() => navigate('/kriteria')}>
              Sesuaikan Bobot
            </button>
            <button className="btn btn-primary btn-sm" onClick={() => navigate('/matriks')}>
              Cek Matriks X
            </button>
          </div>
        </div>
      )}

      {!latest && !data?.live_saw_error && (user?.role === 'admin' || user?.role === 'analis') && (
        <div
          className="alert alert-warning"
          style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 12, flexWrap: 'wrap' }}
        >
          <span>
            Belum ada evaluasi resmi yang dipublikasikan. RateScope menampilkan pratinjau langsung dari data master saat ini.
          </span>
          <button className="btn btn-primary btn-sm" onClick={() => navigate('/saw')}>
            Publikasikan Evaluasi SAW
          </button>
        </div>
      )}

      <AssistantTipCard
        title="Asisten RateScope siap mendampingi"
        message={
          topBank
            ? `Rekomendasi teratas saat ini adalah ${topBank.nama_bank} dengan skor ${topBank.nilai_preferensi_display}. Coba sesuaikan bobot di Simulasi bila kamu punya prioritas setoran atau bunga tertentu.`
            : 'Lengkapi data bank dan kriteria terlebih dahulu agar kami bisa menyusun peringkat deposito terbaik untukmu.'
        }
        size={64}
      />

      <div className="card stagger-item">
        <div className="readiness-card">
          <ProgressRing percent={readiness.percent} size={82} />
          <div>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: 8 }}>
              <h3 className="card-title">
                Kesiapan Keputusan Investasi ({readiness.completedCount}/4 langkah)
              </h3>
              <span className="badge badge-navy">Perjalanan RateScope</span>
            </div>
            <div className="checklist-pills">
              {readiness.steps.map((st) => (
                <button
                  key={st.id}
                  type="button"
                  className={`checklist-item ${st.done ? 'done' : ''}`}
                  onClick={() => navigate(st.path)}
                >
                  <span>{st.done ? '✓' : `0${st.id}`}</span>
                  <span>{st.label}</span>
                </button>
              ))}
            </div>
            <div className="badges-row">
              {readiness.badges.map((b) => (
                <span
                  key={b.id}
                  className={`ach-pill ${b.unlocked ? 'unlocked' : ''}`}
                  title={b.desc}
                >
                  {b.unlocked ? '★' : '○'} {b.label}
                </span>
              ))}
            </div>
          </div>
        </div>
      </div>

      <div className="kpi-grid">
        <TiltCard className="kpi-card stagger-item">
          <div className="kpi-label">Alternatif Bank Aktif</div>
          <div className="kpi-value">
            <CountUpNumber value={data?.total_alternatif ?? 0} decimals={0} />
          </div>
          <div className="kpi-sub">Produk deposito siap evaluasi</div>
        </TiltCard>

        <TiltCard className="kpi-card stagger-item">
          <div className="kpi-label">Kriteria Penilaian</div>
          <div className="kpi-value">
            <CountUpNumber value={data?.total_kriteria ?? 0} decimals={0} />
          </div>
          <div className="kpi-sub tabular-nums">Total Bobot: {data?.total_bobot}</div>
        </TiltCard>

        <TiltCard className="kpi-card stagger-item">
          <div className="kpi-label">
            {latest ? 'Peringkat #1 Resmi' : 'Peringkat #1 Pratinjau'}
          </div>
          <div className="kpi-value" style={{ fontSize: '1.25rem', color: 'var(--green)' }}>
            {topBank ? `${topBank.kode_alternatif}: ${topBank.nama_bank}` : '-'}
          </div>
          <div className="kpi-sub tabular-nums">
            {topBank ? `Skor Vi: ${topBank.nilai_preferensi_display}` : 'Menunggu kelengkapan data'}
          </div>
        </TiltCard>

        <TiltCard className="kpi-card stagger-item">
          <div className="kpi-label">
            {user?.role === 'investor' ? 'Simulasi Tersimpan' : 'Status Publikasi'}
          </div>
          <div className="kpi-value" style={{ fontSize: user?.role === 'investor' ? '1.65rem' : '1.08rem' }}>
            {user?.role === 'investor' ? (
              <CountUpNumber value={data?.jumlah_simulasi ?? 0} decimals={0} />
            ) : latest ? (
              latest.kode_evaluasi
            ) : (
              'Belum Dipublikasikan'
            )}
          </div>
          <div className="kpi-sub">
            {user?.role === 'investor'
              ? 'Skenario bobot pribadi'
              : latest
              ? `Periode: ${latest.periode_evaluasi}`
              : 'Publikasikan lewat menu Perhitungan SAW'}
          </div>
        </TiltCard>
      </div>

      {podiumItems.length > 0 && (
        <div>
          <div className="podium-grid">
            {podiumItems.map((item, idx) => (
              <TiltCard
                key={item.kode_alternatif}
                className={`podium-card stagger-item ${item.peringkat === 1 ? 'rank-1' : ''}`}
                style={{ animationDelay: `${idx * 65}ms` }}
              >
                <div className="podium-top">
                  <span className="podium-rank-pill">Peringkat #{item.peringkat}</span>
                  <span className={badgeClassForKategori(item.kategori_rekomendasi)}>
                    {item.kategori_rekomendasi}
                  </span>
                </div>
                <h4 className="podium-bank">
                  {item.kode_alternatif}: {item.nama_bank}
                </h4>
                <div className="podium-meta">Kategori: {item.kategori_bank}</div>
                <div className="podium-score-row">
                  <span style={{ fontSize: '0.8rem', color: 'var(--text-muted)', fontWeight: 600 }}>
                    Skor Preferensi (Vi)
                  </span>
                  <div className="podium-score">
                    <CountUpNumber value={item.nilai_preferensi_display} decimals={3} />
                  </div>
                </div>
                {item.peringkat === 1 && topInsight && (
                  <div className="insight-line">{topInsight}</div>
                )}
              </TiltCard>
            ))}
          </div>
        </div>
      )}

      {chartItems.length > 0 ? (
        <div className="grid-2">
          <AssistantTipCard
        title="Asisten RateScope siap mendampingi"
        message={
          topBank
            ? `Rekomendasi teratas saat ini adalah ${topBank.nama_bank} dengan skor ${topBank.nilai_preferensi_display}. Coba sesuaikan bobot di Simulasi bila kamu punya prioritas setoran atau bunga tertentu.`
            : 'Lengkapi data bank dan kriteria terlebih dahulu agar kami bisa menyusun peringkat deposito terbaik untukmu.'
        }
        size={64}
      />

      <div className="card stagger-item">
            <div className="card-header">
              <h3 className="card-title">Perbandingan Skor Preferensi (Vi)</h3>
              <span className="badge badge-navy">
                {latest ? `Snapshot ${latest.kode_evaluasi}` : 'Pratinjau Live'}
              </span>
            </div>
            <PreferenceBarChart items={chartItems} />
          </div>

          <AssistantTipCard
        title="Asisten RateScope siap mendampingi"
        message={
          topBank
            ? `Rekomendasi teratas saat ini adalah ${topBank.nama_bank} dengan skor ${topBank.nilai_preferensi_display}. Coba sesuaikan bobot di Simulasi bila kamu punya prioritas setoran atau bunga tertentu.`
            : 'Lengkapi data bank dan kriteria terlebih dahulu agar kami bisa menyusun peringkat deposito terbaik untukmu.'
        }
        size={64}
      />

      <div className="card stagger-item">
            <div className="card-header">
              <h3 className="card-title">Profil Normalisasi Kriteria (Rij)</h3>
              <span className="badge badge-accent">Skala 0.000 - 1.000</span>
            </div>
            <NormalizedRadarChart items={chartItems} />
          </div>
        </div>
      ) : (
        <div className="card">
          <EmptyState
            title="Belum ada peringkat SAW yang siap ditampilkan"
            description="Pastikan minimal 2 bank aktif, bobot kriteria tepat 1.0000, dan seluruh sel matriks keputusan X telah terisi."
            actionLabel={user?.role === 'investor' ? 'Coba Simulasi' : 'Lengkapi Matriks X'}
            onAction={() => navigate(user?.role === 'investor' ? '/simulasi' : '/matriks')}
          />
        </div>
      )}

      {chartItems.length > 0 && (
        <div className="card stagger-item">
          <div className="card-header">
            <h3 className="card-title">
              Peringkat Deposito Bank ({latest ? latest.judul_evaluasi : 'Pratinjau Dataset Aktif'})
            </h3>
          </div>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th className="text-center">Peringkat</th>
                  <th>Kode</th>
                  <th>Nama Bank</th>
                  <th>Kategori</th>
                  <th className="text-right">Nilai Preferensi (Vi)</th>
                  <th>Kategori Rekomendasi</th>
                </tr>
              </thead>
              <tbody>
                {chartItems.map((row, idx) => (
                  <tr key={row.kode_alternatif} className="stagger-item" style={{ animationDelay: `${idx * 40}ms` }}>
                    <td className="text-center">
                      <strong>#{row.peringkat}</strong>
                    </td>
                    <td>{row.kode_alternatif}</td>
                    <td><strong>{row.nama_bank}</strong></td>
                    <td style={{ textTransform: 'capitalize' }}>{row.kategori_bank}</td>
                    <td className="text-right">
                      <strong>{row.nilai_preferensi_display}</strong>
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
          <DisclaimerBanner text={data?.disclaimer} />
        </div>
      )}
    </div>
  );
}
