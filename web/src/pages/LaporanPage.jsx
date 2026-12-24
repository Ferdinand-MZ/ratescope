import React, { useEffect, useState } from 'react';
import { apiRequest, badgeClassForKategori, roundHalfUp3 } from '../services/api';
import DisclaimerBanner from '../components/DisclaimerBanner';
import { EmptyState } from '../components/GamificationWidgets';
import { markUserMilestone } from '../utils/gamification';
import { useAuth } from '../context/AuthContext';

export default function LaporanPage() {
  const { user, navigate } = useAuth();
  const [evaluasis, setEvaluasis] = useState([]);
  const [simulasis, setSimulasis] = useState([]);
  const [selectedEval, setSelectedEval] = useState(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    Promise.all([apiRequest('/api/v1/evaluasi'), apiRequest('/api/v1/simulasi')])
      .then(([evRes, simRes]) => {
        const evList = evRes.data || [];
        setEvaluasis(evList);
        setSimulasis(simRes.data || []);
        if (evList.length > 0) {
          if (user?.id) markUserMilestone(user.id, 'viewedOfficial');
          return apiRequest(`/api/v1/evaluasi/${evList[0].id}`).then((d) => setSelectedEval(d.data));
        }
      })
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, [user?.id]);

  const inspectEval = async (id) => {
    try {
      const res = await apiRequest(`/api/v1/evaluasi/${id}`);
      setSelectedEval(res.data);
    } catch (err) {
      setError(err.message);
    }
  };

  if (loading) return <div className="card">Memuat arsip laporan...</div>;

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-header-title">Laporan Resmi &amp; Ekspor Data</h1>
          <p className="page-header-sub">
            Tinjau arsip evaluasi SAW resmi dan unduh laporan dalam format PDF, Excel, atau CSV.
          </p>
        </div>
        {evaluasis.length > 0 && (
          <div className="page-header-actions">
            <a className="btn btn-primary btn-sm" href={`/api/v1/export/evaluasi/${evaluasis[0].id}/pdf`}>
              Unduh PDF Terbaru
            </a>
            <a className="btn btn-outline btn-sm" href={`/api/v1/export/evaluasi/${evaluasis[0].id}/xlsx`}>
              Unduh Excel
            </a>
          </div>
        )}
      </div>

      {error && <div className="alert alert-error">{error}</div>}

      <div className="card">
        <div className="card-header">
          <h3 className="card-title">Arsip Evaluasi SAW Resmi (Snapshot Kekal)</h3>
        </div>
        {evaluasis.length === 0 ? (
          <EmptyState
            title="Belum ada evaluasi resmi yang dipublikasikan"
            description={
              user?.role === 'investor'
                ? 'Analis belum menerbitkan snapshot evaluasi resmi. Kamu tetap bisa menjalankan simulasi pribadimu sekarang.'
                : 'Publikasikan hasil perhitungan SAW untuk membekukan snapshot resmi yang siap diekspor ke PDF, Excel, dan CSV.'
            }
            actionLabel={user?.role === 'investor' ? 'Buka Simulasi Bobot' : 'Buka Perhitungan SAW'}
            onAction={() => navigate(user?.role === 'investor' ? '/simulasi' : '/saw')}
          />
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Kode Evaluasi</th>
                  <th>Judul</th>
                  <th>Periode</th>
                  <th>Status</th>
                  <th>Tanggal Publikasi</th>
                  <th className="text-right">Unduh Laporan</th>
                </tr>
              </thead>
              <tbody>
                {evaluasis.map((e) => (
                  <tr key={e.id}>
                    <td><strong>{e.kode_evaluasi}</strong></td>
                    <td>{e.judul_evaluasi}</td>
                    <td>{e.periode_evaluasi}</td>
                    <td>
                      {e.is_latest ? (
                        <span className="badge badge-emerald">Terbaru</span>
                      ) : (
                        <span className="badge badge-navy">Arsip</span>
                      )}
                    </td>
                    <td>{new Date(e.created_at).toLocaleString('id-ID')}</td>
                    <td className="text-right">
                      <div className="btn-group" style={{ justifyContent: 'flex-end' }}>
                        <button className="btn btn-outline btn-sm" onClick={() => inspectEval(e.id)}>
                          Lihat
                        </button>
                        <a className="btn btn-primary btn-sm" href={`/api/v1/export/evaluasi/${e.id}/pdf`}>
                          PDF
                        </a>
                        <a className="btn btn-dark btn-sm" href={`/api/v1/export/evaluasi/${e.id}/xlsx`}>
                          Excel
                        </a>
                        <a className="btn btn-outline btn-sm" href={`/api/v1/export/evaluasi/${e.id}/csv`}>
                          CSV
                        </a>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {selectedEval && (
        <div className="card">
          <div className="card-header">
            <h3 className="card-title">
              Rincian Snapshot: {selectedEval.kode_evaluasi} ({selectedEval.judul_evaluasi})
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
                  <th>Rekomendasi</th>
                </tr>
              </thead>
              <tbody>
                {(selectedEval.details || []).map((d) => (
                  <tr key={d.id}>
                    <td className="text-center"><strong>#{d.peringkat}</strong></td>
                    <td>{d.kode_alternatif_snapshot}</td>
                    <td><strong>{d.nama_bank_snapshot}</strong></td>
                    <td style={{ textTransform: 'capitalize' }}>{d.kategori_bank_snapshot}</td>
                    <td className="text-right"><strong>{roundHalfUp3(d.nilai_preferensi)}</strong></td>
                    <td>
                      <span className={badgeClassForKategori(d.kategori_rekomendasi)}>
                        {d.kategori_rekomendasi}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <DisclaimerBanner />
        </div>
      )}

      <div className="card">
        <div className="card-header">
          <h3 className="card-title">Ekspor Simulasi Investor Pribadi</h3>
        </div>
        {simulasis.length === 0 ? (
          <EmptyState
            title="Belum ada simulasi pribadi tersimpan"
            description="Simpan skenario bobot kustom di halaman Simulasi untuk mengekspor laporan PDF, Excel, atau CSV."
            actionLabel="Buat Simulasi"
            onAction={() => navigate('/simulasi')}
          />
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Nama Skenario</th>
                  <th>Filter Kategori</th>
                  <th className="text-right">Skor Terbaik</th>
                  <th>Tanggal</th>
                  <th className="text-right">Unduh</th>
                </tr>
              </thead>
              <tbody>
                {simulasis.map((s) => (
                  <tr key={s.id}>
                    <td><strong>{s.nama_skenario}</strong></td>
                    <td style={{ textTransform: 'capitalize' }}>{s.filter_kategori_bank || 'Semua'}</td>
                    <td className="text-right">{roundHalfUp3(s.skor_terbaik)}</td>
                    <td>{new Date(s.created_at).toLocaleString('id-ID')}</td>
                    <td className="text-right">
                      <div className="btn-group" style={{ justifyContent: 'flex-end' }}>
                        <a className="btn btn-primary btn-sm" href={`/api/v1/export/simulasi/${s.id}/pdf`}>PDF</a>
                        <a className="btn btn-dark btn-sm" href={`/api/v1/export/simulasi/${s.id}/xlsx`}>Excel</a>
                        <a className="btn btn-outline btn-sm" href={`/api/v1/export/simulasi/${s.id}/csv`}>CSV</a>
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
  );
}
