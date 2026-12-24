import React, { useEffect, useState } from 'react';
import { apiRequest, formatIDR, roundHalfUp3 } from '../services/api';
import DisclaimerBanner from '../components/DisclaimerBanner';
import CountUpNumber from '../components/CountUpNumber';
import TiltCard from '../components/TiltCard';
import { markUserMilestone } from '../utils/gamification';
import { useAuth } from '../context/AuthContext';

export default function PerbandinganPage() {
  const { user } = useAuth();
  const [dash, setDash] = useState(null);
  const [selectedIDs, setSelectedIDs] = useState([]);
  const [pokok, setPokok] = useState('10000000');
  const [sukuBunga, setSukuBunga] = useState('4.50');
  const [tenorBulan, setTenorBulan] = useState('12');
  const [calcRes, setCalcRes] = useState(null);
  const [calculating, setCalculating] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    apiRequest('/api/v1/dashboard')
      .then((res) => {
        setDash(res);
        const alts = res.alternatifs || [];
        const initSelected = alts.slice(0, 3).map((a) => a.id);
        setSelectedIDs(initSelected);
        if (initSelected.length >= 2 && user?.id) {
          markUserMilestone(user.id, 'comparedBanks');
        }
      })
      .catch((err) => setError(err.message));
  }, [user?.id]);

  const alts = dash?.alternatifs || [];
  const krits = dash?.kriterias || [];
  const vals = dash?.nilai || [];
  const liveMap = {};
  (dash?.live_saw?.hasil || []).forEach((h) => {
    liveMap[h.alternatif_id] = h;
  });

  const getCellVal = (altID, kritID) => {
    const found = vals.find((v) => v.alternatif_id === altID && v.kriteria_id === kritID);
    return found ? Number(found.nilai) : null;
  };

  const toggleSelect = (id) => {
    if (user?.id) markUserMilestone(user.id, 'comparedBanks');
    setSelectedIDs((prev) => {
      if (prev.includes(id)) {
        return prev.length > 2 ? prev.filter((x) => x !== id) : prev;
      }
      if (prev.length >= 4) return [...prev.slice(1), id];
      return [...prev, id];
    });
  };

  const comparedAlts = alts.filter((a) => selectedIDs.includes(a.id));

  const bestPerKrit = {};
  krits.forEach((k) => {
    const numbers = comparedAlts
      .map((a) => getCellVal(a.id, k.id))
      .filter((v) => v !== null);
    if (numbers.length > 0) {
      bestPerKrit[k.id] = k.sifat === 'cost' ? Math.min(...numbers) : Math.max(...numbers);
    }
  });

  const applyBankToCalculator = (alt) => {
    const c1 = krits.find((k) => k.kode_kriteria === 'C1');
    const c3 = krits.find((k) => k.kode_kriteria === 'C3');
    if (c1) {
      const rate = getCellVal(alt.id, c1.id);
      if (rate !== null) {
        setSukuBunga(String(Math.min(25, Math.max(0.01, rate))));
      }
    }
    if (c3) {
      const ten = getCellVal(alt.id, c3.id);
      if (ten !== null) {
        setTenorBulan(String(Math.min(60, Math.max(1, Math.round(ten)))));
      }
    }
  };

  const handleCalculate = async (e) => {
    e.preventDefault();
    if (calculating) return;
    setError('');

    const trimmedPokok = String(pokok).trim();
    const trimmedRate = String(sukuBunga).trim();
    const numPokok = Number(trimmedPokok);
    const numRate = Number(trimmedRate);
    const numTenor = Number(tenorBulan);

    if (!trimmedPokok || !Number.isFinite(numPokok) || numPokok < 100_000) {
      setError('Nominal pokok penempatan minimal Rp 100.000.');
      return;
    }
    if (numPokok > 1_000_000_000_000) {
      setError('Nominal pokok penempatan maksimal Rp 1 triliun.');
      return;
    }
    if (!trimmedRate || !Number.isFinite(numRate) || numRate < 0.01 || numRate > 25) {
      setError('Suku bunga deposito harus berada antara 0,01% hingga 25% p.a.');
      return;
    }
    if (!Number.isInteger(numTenor) || numTenor <= 0 || numTenor > 60) {
      setError('Tenor deposito harus berupa bilangan bulat antara 1 hingga 60 bulan.');
      return;
    }

    setCalculating(true);
    try {
      const res = await apiRequest('/api/v1/kalkulator/bunga', {
        method: 'POST',
        body: JSON.stringify({
          pokok: trimmedPokok,
          suku_bunga: trimmedRate,
          tenor_bulan: numTenor,
        }),
      });
      setCalcRes(res.data);
      if (user?.id) markUserMilestone(user.id, 'calculatedInterest');
    } catch (err) {
      setError(err.message);
    } finally {
      setCalculating(false);
    }
  };

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-header-title">Perbandingan &amp; Kalkulator Bunga</h1>
          <p className="page-header-sub">
            Adu 2–4 produk deposito secara langsung dan hitung proyeksi bunga bersih setelah PPh Final 20%.
          </p>
        </div>
      </div>

      {error && <div className="alert alert-error">{error}</div>}

      <div className="card">
        <div className="card-header">
          <div>
            <h3 className="card-title">Perbandingan Head-to-Head (Pilih 2–4 Bank)</h3>
            <div style={{ fontSize: '0.82rem', color: 'var(--text-muted)', marginTop: 2 }}>
              Klik bank yang ingin diadu, lalu nilai terbaik di tiap kriteria otomatis ditandai hijau.
            </div>
          </div>
        </div>
        <div className="btn-group" style={{ marginBottom: 16 }}>
          {alts.map((a) => {
            const active = selectedIDs.includes(a.id);
            return (
              <button
                key={a.id}
                type="button"
                className={`btn btn-sm ${active ? 'btn-primary' : 'btn-outline'}`}
                onClick={() => toggleSelect(a.id)}
              >
                {a.kode_alternatif}: {a.nama_bank}
              </button>
            );
          })}
        </div>

        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Atribut / Kriteria</th>
                {comparedAlts.map((a) => (
                  <th key={a.id}>
                    {a.kode_alternatif}: {a.nama_bank}
                    <div style={{ marginTop: 6 }}>
                      <button
                        type="button"
                        className="btn btn-outline btn-sm"
                        onClick={() => applyBankToCalculator(a)}
                      >
                        Pakai di Kalkulator
                      </button>
                    </div>
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              <tr>
                <td><strong>Kategori &amp; LPS</strong></td>
                {comparedAlts.map((a) => (
                  <td key={a.id} style={{ textTransform: 'capitalize' }}>
                    {a.kategori_bank} | {a.dijamin_lps ? 'Dijamin LPS' : 'Non-LPS'}
                  </td>
                ))}
              </tr>
              {krits.map((k) => (
                <tr key={k.id}>
                  <td>
                    <strong>{k.kode_kriteria}: {k.nama_kriteria}</strong>
                    <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>
                      {k.sifat.toUpperCase()} ({k.satuan})
                    </div>
                  </td>
                  {comparedAlts.map((a) => {
                    const val = getCellVal(a.id, k.id);
                    const isBest = val !== null && val === bestPerKrit[k.id];
                    return (
                      <td key={a.id} className={isBest ? 'highlight-best' : ''}>
                        {val !== null ? `${val} ${k.satuan}` : '-'} {isBest ? ' (Terbaik)' : ''}
                      </td>
                    );
                  })}
                </tr>
              ))}
              <tr>
                <td><strong>Skor SAW Saat Ini (Vi)</strong></td>
                {comparedAlts.map((a) => {
                  const item = liveMap[a.id];
                  return (
                    <td key={a.id}>
                      <strong>{item ? `${roundHalfUp3(item.nilai_preferensi)} (Rank #${item.peringkat})` : '-'}</strong>
                    </td>
                  );
                })}
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div className="card">
        <div className="card-header">
          <h3 className="card-title">Kalkulator Estimasi Proyeksi Bunga Deposito</h3>
          <span className="badge badge-navy">PPh Final 20% jika Pokok &gt; Rp 7.500.000</span>
        </div>

        <form onSubmit={handleCalculate}>
          <div className="form-grid">
            <div className="form-group">
              <label className="form-label">Nominal Pokok Penempatan (Rp)</label>
              <input
                type="number"
                min="100000"
                max="1000000000000"
                step="any"
                className="form-control tabular-nums"
                value={pokok}
                onChange={(e) => setPokok(e.target.value)}
                required
              />
              {pokok !== '' && Number.isFinite(Number(pokok)) && Number(pokok) > 0 && (
                <div style={{ fontSize: '0.76rem', color: 'var(--text-muted)' }} className="tabular-nums">
                  {formatIDR(Number(pokok))} (Min. Rp 100 ribu – Maks. Rp 1 triliun)
                </div>
              )}
            </div>
            <div className="form-group">
              <label className="form-label">Suku Bunga (% p.a.)</label>
              <input
                type="number"
                min="0.01"
                max="25"
                step="any"
                className="form-control tabular-nums"
                value={sukuBunga}
                onChange={(e) => setSukuBunga(e.target.value)}
                required
              />
            </div>
            <div className="form-group">
              <label className="form-label">Tenor (Bulan)</label>
              <input
                type="number"
                min="1"
                max="60"
                className="form-control tabular-nums"
                value={tenorBulan}
                onChange={(e) => setTenorBulan(e.target.value)}
                required
              />
            </div>
          </div>
          <button type="submit" className="btn btn-primary" disabled={calculating}>
            {calculating ? 'Menghitung...' : 'Hitung Proyeksi Bunga'}
          </button>
        </form>

        {calcRes && (
          <div>
            <div className="kpi-grid" style={{ marginTop: 20, marginBottom: 0 }}>
              <TiltCard className="kpi-card">
                <div className="kpi-label">Bunga Kotor</div>
                <div className="kpi-value" style={{ fontSize: '1.25rem' }}>
                  <CountUpNumber value={calcRes.bunga_kotor} formatter={formatIDR} />
                </div>
              </TiltCard>
              <TiltCard className="kpi-card">
                <div className="kpi-label">Estimasi PPh Final ({calcRes.kena_pajak ? '20%' : '0%'})</div>
                <div className="kpi-value" style={{ fontSize: '1.25rem', color: calcRes.kena_pajak ? 'var(--red)' : 'var(--green)' }}>
                  <CountUpNumber value={calcRes.pph_final} formatter={formatIDR} />
                </div>
              </TiltCard>
              <TiltCard className="kpi-card">
                <div className="kpi-label">Bunga Bersih Diterima</div>
                <div className="kpi-value" style={{ fontSize: '1.25rem', color: 'var(--green)' }}>
                  <CountUpNumber value={calcRes.bunga_bersih} formatter={formatIDR} />
                </div>
              </TiltCard>
              <TiltCard className="kpi-card">
                <div className="kpi-label">Total Dana Saat Jatuh Tempo</div>
                <div className="kpi-value" style={{ fontSize: '1.25rem' }}>
                  <CountUpNumber value={calcRes.total_akhir} formatter={formatIDR} />
                </div>
              </TiltCard>
            </div>
            <div className="insight-line">
              {calcRes.kena_pajak
                ? `Karena pokok penempatan di atas Rp 7.500.000, imbal hasilmu dipotong PPh Final 20% (${formatIDR(calcRes.pph_final)}) sehingga keuntungan bersih setelah ${calcRes.tenor_bulan} bulan adalah ${formatIDR(calcRes.bunga_bersih)}.`
                : `Pokok penempatanmu sampai Rp 7.500.000 sehingga bebas PPh Final 20%, jadi seluruh bunga ${formatIDR(calcRes.bunga_bersih)} masuk utuh untukmu!`}
            </div>
          </div>
        )}
        <DisclaimerBanner text={calcRes?.disclaimer || dash?.disclaimer} />
      </div>
    </div>
  );
}
