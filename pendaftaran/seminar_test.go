package pendaftaran_test

import (
	"errors"
	"strings"
	"testing"

	"praktikum/pendaftaran"
)

func TestDaftarBusinessRules(t *testing.T) {
	t.Run("jumlah 0 ditolak dan kuota tidak berubah", func(t *testing.T) {
		s, err := pendaftaran.NewSesiSeminar("Go Workshop", 50000, 10)
		if err != nil {
			t.Fatalf("NewSesiSeminar gagal: %v", err)
		}

		err = s.Daftar(0)
		if !errors.Is(err, pendaftaran.ErrJumlahTidakValid) {
			t.Fatalf("expected ErrJumlahTidakValid, got %v", err)
		}
		if s.KuotaTersedia() != 10 {
			t.Fatalf("kuota berubah: expected 10, got %d", s.KuotaTersedia())
		}
	})

	t.Run("jumlah negatif ditolak dan kuota tidak berubah", func(t *testing.T) {
		s, err := pendaftaran.NewSesiSeminar("Go Workshop", 50000, 10)
		if err != nil {
			t.Fatalf("NewSesiSeminar gagal: %v", err)
		}

		err = s.Daftar(-2)
		if !errors.Is(err, pendaftaran.ErrJumlahTidakValid) {
			t.Fatalf("expected ErrJumlahTidakValid, got %v", err)
		}
		if s.KuotaTersedia() != 10 {
			t.Fatalf("kuota berubah: expected 10, got %d", s.KuotaTersedia())
		}
	})

	t.Run("jumlah melebihi kuota ditolak dan kuota tidak berubah", func(t *testing.T) {
		s, err := pendaftaran.NewSesiSeminar("Go Workshop", 50000, 4)
		if err != nil {
			t.Fatalf("NewSesiSeminar gagal: %v", err)
		}

		err = s.Daftar(5)
		if !errors.Is(err, pendaftaran.ErrKuotaTidakCukup) {
			t.Fatalf("expected ErrKuotaTidakCukup, got %v", err)
		}
		if s.KuotaTersedia() != 4 {
			t.Fatalf("kuota berubah: expected 4, got %d", s.KuotaTersedia())
		}
	})

	t.Run("jumlah tersedia berhasil dan kuota berkurang", func(t *testing.T) {
		s, err := pendaftaran.NewSesiSeminar("Go Workshop", 50000, 4)
		if err != nil {
			t.Fatalf("NewSesiSeminar gagal: %v", err)
		}

		if err := s.Daftar(2); err != nil {
			t.Fatalf("Daftar(2) gagal: %v", err)
		}
		if s.KuotaTersedia() != 2 {
			t.Fatalf("expected kuota 2, got %d", s.KuotaTersedia())
		}

		if err := s.Daftar(2); err != nil {
			t.Fatalf("Daftar(2) hingga kuota habis gagal: %v", err)
		}
		if s.KuotaTersedia() != 0 {
			t.Fatalf("expected kuota 0, got %d", s.KuotaTersedia())
		}
	})

	t.Run("kuota SeminarDaring tidak berubah saat pendaftaran ditolak", func(t *testing.T) {
		d, err := pendaftaran.NewSeminarDaring("Cloud Native", 100000, 3, 4)
		if err != nil {
			t.Fatalf("NewSeminarDaring gagal: %v", err)
		}

		for _, jumlah := range []int{0, -1, 4} {
			if err := d.Daftar(jumlah); err == nil {
				t.Fatalf("expected error for Daftar(%d)", jumlah)
			}
		}
		if d.KuotaTersedia() != 3 {
			t.Fatalf("kuota SeminarDaring berubah: expected 3, got %d", d.KuotaTersedia())
		}
		if !strings.Contains(d.Label(), "4 modul") || strings.Contains(d.Info(), "4 modul") {
			t.Fatalf("Label/Info tidak sesuai: Label=%q Info=%q", d.Label(), d.Info())
		}
	})

	t.Run("kuota SeminarLuring tidak berubah saat pendaftaran ditolak", func(t *testing.T) {
		l, err := pendaftaran.NewSeminarLuring("AI Kampus", 75000, 6, 40)
		if err != nil {
			t.Fatalf("NewSeminarLuring gagal: %v", err)
		}

		for _, jumlah := range []int{0, -3, 10} {
			if err := l.Daftar(jumlah); err == nil {
				t.Fatalf("expected error for Daftar(%d)", jumlah)
			}
		}
		if l.KuotaTersedia() != 6 {
			t.Fatalf("kuota SeminarLuring berubah: expected 6, got %d", l.KuotaTersedia())
		}
	})
}

func TestConstructorValidations(t *testing.T) {
	t.Run("NewSesiSeminar", func(t *testing.T) {
		cases := []struct {
			name    string
			judul   string
			biaya   int64
			kuota   int
			wantErr bool
		}{
			{"judul kosong", "", 50000, 10, true},
			{"judul hanya spasi", "   ", 50000, 10, true},
			{"biaya 0", "Seminar", 0, 10, true},
			{"biaya negatif", "Seminar", -100, 10, true},
			{"kuota negatif", "Seminar", 50000, -1, true},
			{"valid termasuk kuota 0", "Seminar", 50000, 0, false},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				s, err := pendaftaran.NewSesiSeminar(tc.judul, tc.biaya, tc.kuota)
				if tc.wantErr && (err == nil || s != nil) {
					t.Fatalf("expected error & nil, got s=%+v err=%v", s, err)
				}
				if !tc.wantErr && (err != nil || s == nil) {
					t.Fatalf("unexpected s=%+v err=%v", s, err)
				}
			})
		}
	})

	t.Run("NewSeminarDaring", func(t *testing.T) {
		cases := []struct {
			name        string
			judul       string
			biaya       int64
			kuota       int
			jumlahModul int
			wantErr     bool
		}{
			{"jumlah modul 0", "Web", 25000, 10, 0, true},
			{"jumlah modul negatif", "Web", 25000, 10, -2, true},
			{"judul kosong diteruskan", "  ", 25000, 10, 3, true},
			{"valid", "Web", 25000, 10, 3, false},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				d, err := pendaftaran.NewSeminarDaring(tc.judul, tc.biaya, tc.kuota, tc.jumlahModul)
				if tc.wantErr && (err == nil || d != nil) {
					t.Fatalf("expected error & nil, got d=%+v err=%v", d, err)
				}
				if !tc.wantErr && (err != nil || d == nil) {
					t.Fatalf("unexpected d=%+v err=%v", d, err)
				}
			})
		}
	})

	t.Run("NewSeminarLuring", func(t *testing.T) {
		cases := []struct {
			name           string
			judul          string
			biaya          int64
			kuota          int
			kapasitasRuang int
			wantErr        bool
		}{
			{"kapasitas ruang 0", "Aula", 25000, 10, 0, true},
			{"kapasitas ruang negatif", "Aula", 25000, 10, -5, true},
			{"biaya tidak valid diteruskan", "Aula", 0, 10, 40, true},
			{"valid", "Aula", 25000, 30, 40, false},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				l, err := pendaftaran.NewSeminarLuring(tc.judul, tc.biaya, tc.kuota, tc.kapasitasRuang)
				if tc.wantErr && (err == nil || l != nil) {
					t.Fatalf("expected error & nil, got l=%+v err=%v", l, err)
				}
				if !tc.wantErr && (err != nil || l == nil) {
					t.Fatalf("unexpected l=%+v err=%v", l, err)
				}
			})
		}
	})
}