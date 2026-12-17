const STORAGE_PREFIX = 'ratescope_progress_v1_';

const DEFAULT_PROGRESS = {
  viewedOfficial: false,
  triedSimulation: false,
  comparedBanks: false,
  calculatedInterest: false,
  publishedSaw: false,
};

export function getUserProgress(userId) {
  if (!userId || typeof window === 'undefined') return { ...DEFAULT_PROGRESS };
  try {
    const raw = window.localStorage.getItem(STORAGE_PREFIX + String(userId));
    if (!raw) return { ...DEFAULT_PROGRESS };
    return { ...DEFAULT_PROGRESS, ...JSON.parse(raw) };
  } catch {
    return { ...DEFAULT_PROGRESS };
  }
}

export function markUserMilestone(userId, key) {
  if (!userId || typeof window === 'undefined' || !key) return;
  try {
    const current = getUserProgress(userId);
    if (current[key]) return;
    current[key] = true;
    window.localStorage.setItem(STORAGE_PREFIX + String(userId), JSON.stringify(current));
  } catch {
    // ignore storage quota errors
  }
}

export function getTimeGreeting(namaLengkap) {
  const hour = new Date().getHours();
  let salam = 'Selamat malam';
  if (hour >= 4 && hour < 11) salam = 'Selamat pagi';
  else if (hour >= 11 && hour < 15) salam = 'Selamat siang';
  else if (hour >= 15 && hour < 18) salam = 'Selamat sore';

  const firstName = (namaLengkap || 'Rekan').trim().split(/\s+/)[0];
  return `${salam}, ${firstName}`;
}

export function computeReadinessAndBadges({ user, dash, progress }) {
  const hasOfficial = Boolean(dash?.latest_evaluasi);
  const simCount = Number(dash?.jumlah_simulasi || 0);

  const step1Done = progress.viewedOfficial || hasOfficial;
  const step2Done = progress.triedSimulation || simCount > 0;
  const step3Done = progress.comparedBanks;
  const step4Done = progress.calculatedInterest;

  const steps = [
    { id: 1, label: 'Pahami rekomendasi resmi terbaru', done: step1Done, path: '/laporan' },
    { id: 2, label: 'Coba simulasi bobot kustom pertama', done: step2Done, path: '/simulasi' },
    { id: 3, label: 'Bandingkan minimal 2 bank head-to-head', done: step3Done, path: '/perbandingan' },
    { id: 4, label: 'Cek proyeksi bunga bersih di kalkulator', done: step4Done, path: '/perbandingan' },
  ];

  const completedCount = steps.filter((s) => s.done).length;
  const percent = Math.round((completedCount / steps.length) * 100);

  const badges = [
    {
      id: 'first_sim',
      label: 'First Simulasi',
      desc: 'Pernah mencoba simulasi bobot pribadi',
      unlocked: step2Done,
    },
    {
      id: 'strategist',
      label: 'Strategist',
      desc: 'Menyimpan minimal 1 skenario simulasi',
      unlocked: simCount > 0,
    },
    {
      id: 'sharp_eye',
      label: 'Sharp Eye',
      desc: 'Membandingkan bank & menghitung bunga bersih',
      unlocked: step3Done && step4Done,
    },
  ];

  if (user?.role === 'admin' || user?.role === 'analis') {
    badges.push({
      id: 'data_steward',
      label: 'Data Steward',
      desc: 'Melengkapi matriks & memublikasikan evaluasi SAW',
      unlocked: hasOfficial || progress.publishedSaw,
    });
  }

  return { steps, completedCount, percent, badges };
}

export function buildTopBankInsight(topItem) {
  if (!topItem) return '';
  const rincian = topItem.rincian || [];
  const c1 = rincian.find((r) => r.kode_kriteria === 'C1');
  const c2 = rincian.find((r) => r.kode_kriteria === 'C2');

  if (c1 && c2) {
    const rate = Number(c1.nilai_aktual).toFixed(2);
    const minDep = Number(c2.nilai_aktual).toFixed(2).replace(/\.00$/, '');
    return `Dengan bunga ${rate}% p.a. dan setoran awal ringan Rp ${minDep} Juta, ${topItem.nama_bank} jadi opsi paling bersahabat saat ini.`;
  }
  return `${topItem.nama_bank} meraih skor SAW tertinggi (${topItem.nilai_preferensi_display}) dan masuk kategori ${topItem.kategori_rekomendasi}.`;
}
