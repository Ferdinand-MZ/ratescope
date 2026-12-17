import React, { useEffect, useState, useCallback } from 'react';
import { apiRequest } from '../services/api';
import { EmptyState } from '../components/GamificationWidgets';
import { useAuth } from '../context/AuthContext';

export default function MatriksPage() {
  const { navigate } = useAuth();
  const [matrixData, setMatrixData] = useState(null);
  const [cells, setCells] = useState({});
  const [sumber, setSumber] = useState('Data Referensi Resmi Bank');
  const [tanggal, setTanggal] = useState(() => new Date().toISOString().slice(0, 10));
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const loadData = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const res = await apiRequest('/api/v1/matriks');
      setMatrixData(res);
      const map = {};
      (res.nilai || []).forEach((n) => {
        map[`${n.alternatif_id}_${n.kriteria_id}`] = String(n.nilai);
      });
      setCells(map);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const alts = matrixData?.alternatifs || [];
  const krits = matrixData?.kriterias || [];

  const missingList = [];
  alts.forEach((a) => {
    krits.forEach((k) => {
      const v = cells[`${a.id}_${k.id}`];
      if (v === undefined || v === '') {
        missingList.push(`${a.kode_alternatif}-${k.kode_kriteria}`);
      }
    });
  });

  const handleSave = async (e) => {
    e.preventDefault();
    if (saving) return;
    setError('');
    setSuccess('');
    setSaving(true);
    try {
      const entries = [];
      for (const a of alts) {
        for (const k of krits) {
          const raw = cells[`${a.id}_${k.id}`];
          if (raw !== undefined && raw !== '') {
            entries.push({
              alternatif_id: a.id,
              kriteria_id: k.id,
              nilai: String(raw),
              sumber_data: sumber,
              tanggal_berlaku: tanggal,
            });
          }
        }
      }
      await apiRequest('/api/v1/matriks', {
        method: 'PUT',
        body: JSON.stringify({ entries }),
      });
      setSuccess('Matriks keputusan X berhasil disimpan secara transaksional.');
      await loadData();
    } catch (err) {
      setError(err.message);
    } finally {
      setSaving(false);
    }
  };

  if (loading) return <div className="card">Memuat matriks keputusan X...</div>;

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-header-title">Matriks Keputusan (X)</h1>
          <p className="page-header-sub">
            Lengkapi nilai aktual tiap alternatif bank terhadap seluruh kriteria aktif ({alts.length} &times; {krits.length}).
          </p>
        </div>
        <div className="page-header-actions">
          <span className={`badge ${missingList.length === 0 ? 'badge-emerald' : 'badge-amber'}`}>
            {missingList.length === 0
              ? `Matriks Lengkap (${alts.length * krits.length}/${alts.length * krits.length} sel)`
              : `Kurang ${missingList.length} sel (${missingList.join(', ')})`}
          </span>
        </div>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="card">
        <div className="card-header">
          <h3 className="card-title">Input Nilai Matriks Keputusan X</h3>
        </div>

        {alts.length < 2 || krits.length < 2 ? (
          <EmptyState
            title="Matriks butuh minimal 2 alternatif & 2 kriteria aktif"
            description="Tambahkan atau aktifkan kembali alternatif bank dan kriteria agar matriks keputusan X dapat diisi."
            actionLabel={alts.length < 2 ? 'Kelola Alternatif Bank' : 'Kelola Kriteria'}
            onAction={() => navigate(alts.length < 2 ? '/alternatif' : '/kriteria')}
          />
        ) : (
          <form onSubmit={handleSave}>
          <div className="form-grid" style={{ marginBottom: 16 }}>
            <div className="form-group">
              <label className="form-label">Sumber Data</label>
              <input
                className="form-control"
                value={sumber}
                onChange={(e) => setSumber(e.target.value)}
              />
            </div>
            <div className="form-group">
              <label className="form-label">Tanggal Berlaku</label>
              <input
                type="date"
                className="form-control"
                value={tanggal}
                onChange={(e) => setTanggal(e.target.value)}
              />
            </div>
          </div>

          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Alternatif Bank</th>
                  {krits.map((k) => (
                    <th key={k.id}>
                      {k.kode_kriteria}: {k.nama_kriteria}
                      <div style={{ fontSize: '0.72rem', fontWeight: 500, color: 'var(--text-muted)' }}>
                        {k.sifat.toUpperCase()} ({k.satuan}) | W: {Number(k.bobot).toFixed(4)}
                      </div>
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {alts.map((a) => (
                  <tr key={a.id}>
                    <td>
                      <strong>{a.kode_alternatif}</strong>: {a.nama_bank}
                      <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>{a.nama_produk}</div>
                    </td>
                    {krits.map((k) => {
                      const key = `${a.id}_${k.id}`;
                      return (
                        <td key={k.id} style={{ minWidth: 140 }}>
                          <input
                            type="number"
                            step="0.0001"
                            min={k.sifat === 'cost' ? '0.0001' : '0'}
                            className="form-control tabular-nums"
                            value={cells[key] ?? ''}
                            onChange={(e) => setCells({ ...cells, [key]: e.target.value })}
                            required
                          />
                        </td>
                      );
                    })}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <div style={{ marginTop: 16, display: 'flex', justifyContent: 'flex-end' }}>
            <button type="submit" className="btn btn-primary" disabled={saving || alts.length < 2 || krits.length < 2}>
              {saving ? 'Menyimpan...' : 'Simpan Matriks Keputusan X'}
            </button>
          </div>
        </form>
        )}
      </div>
    </div>
  );
}
