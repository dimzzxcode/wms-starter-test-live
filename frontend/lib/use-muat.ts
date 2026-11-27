"use client";

import { useEffect, useRef, useState } from "react";

// Tanpa batas waktu, permintaan yang menggantung akan mengunci tombol selamanya.
export const BATAS_WAKTU_MS = 15_000;

// Hasil selalu membawa nomor permintaannya, supaya tidak pernah tampil untuk permintaan lain.
type Hasil<T> = { nomor: number } & ({ data: T } | { galat: string });

/**
 * Memuat data dengan satu permintaan pada satu waktu.
 * Permintaan yang sudah digantikan dibatalkan dan hasilnya diabaikan.
 *
 * `ambil` harus fungsi tetap (didefinisikan di luar komponen).
 */
export function useMuat<P, T>(awal: P, ambil: (parameter: P, signal: AbortSignal) => Promise<T>) {
  const [permintaan, setPermintaan] = useState({ nomor: 0, parameter: awal });
  const [hasil, setHasil] = useState<Hasil<T> | null>(null);
  // Kunci seketika: klik kedua bisa datang sebelum tombol sempat dirender nonaktif.
  const terkunci = useRef(true);

  useEffect(() => {
    const { nomor, parameter } = permintaan;
    const pembatal = new AbortController();
    let usang = false; // true bila permintaan ini sudah digantikan atau halaman ditutup
    let habisWaktu = false;
    terkunci.current = true;
    const pewaktu = setTimeout(() => {
      habisWaktu = true;
      pembatal.abort();
    }, BATAS_WAKTU_MS);

    function selesai(baru: Hasil<T>) {
      if (usang) return;
      terkunci.current = false;
      setHasil(baru);
    }

    ambil(parameter, pembatal.signal)
      .then((data) => {
        // Body yang terpotong karena batas waktu juga bisa sampai di sini.
        if (pembatal.signal.aborted) throw new Error("dibatalkan");
        selesai({ nomor, data });
      })
      .catch((e: unknown) => {
        const galat = habisWaktu
          ? "Backend terlalu lama membalas. Tekan Muat ulang untuk mencoba lagi."
          : e instanceof Error
            ? e.message
            : String(e);
        selesai({ nomor, galat });
      })
      .finally(() => clearTimeout(pewaktu));

    return () => {
      usang = true;
      clearTimeout(pewaktu);
      pembatal.abort();
    };
  }, [permintaan, ambil]);

  /** Mengambil kunci. false berarti ada proses lain yang belum selesai. */
  function kunci() {
    if (terkunci.current) return false;
    terkunci.current = true;
    return true;
  }

  /** Memulai permintaan baru. Pemanggil harus sudah memegang kunci. */
  function muat(parameter: P) {
    setPermintaan((p) => ({ nomor: p.nomor + 1, parameter }));
  }

  const memuat = hasil?.nomor !== permintaan.nomor;
  return { parameter: permintaan.parameter, hasil, memuat, kunci, muat };
}
