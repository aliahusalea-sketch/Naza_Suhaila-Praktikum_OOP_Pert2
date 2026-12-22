package pendaftaran

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrKuotaTidakCukup  = errors.New("kuota tidak cukup")
	ErrJumlahTidakValid = errors.New("jumlah pendaftaran harus lebih dari nol")
)

// SesiSeminar menyimpan data dan perilaku umum sesi seminar yang dapat didaftari.
type SesiSeminar struct {
	judul            string
	biayaPendaftaran int64
	kuota            int
}

// NewSesiSeminar membuat SesiSeminar setelah memvalidasi data dasarnya.
func NewSesiSeminar(judul string, biayaPendaftaran int64, kuota int) (*SesiSeminar, error) {
	judul = strings.TrimSpace(judul)

	if judul == "" {
		return nil, errors.New("judul seminar tidak boleh kosong")
	}
	if biayaPendaftaran <= 0 {
		return nil, errors.New("biaya pendaftaran harus lebih dari nol")
	}
	if kuota < 0 {
		return nil, errors.New("kuota tidak boleh negatif")
	}

	return &SesiSeminar{
		judul:            judul,
		biayaPendaftaran: biayaPendaftaran,
		kuota:            kuota,
	}, nil
}

func (s *SesiSeminar) Judul() string           { return s.judul }
func (s *SesiSeminar) BiayaPendaftaran() int64 { return s.biayaPendaftaran }
func (s *SesiSeminar) KuotaTersedia() int      { return s.kuota }

// Label menghasilkan nama dasar sesi seminar.
func (s *SesiSeminar) Label() string {
	return s.judul
}

// Info memanggil Label milik SesiSeminar melalui receiver SesiSeminar.
func (s *SesiSeminar) Info() string {
	return fmt.Sprintf("%s - Rp%d/peserta", s.Label(), s.biayaPendaftaran)
}

// Daftar menjaga business rule: jumlah harus positif dan tidak boleh melebihi kuota.
func (s *SesiSeminar) Daftar(jumlah int) error {
	if jumlah <= 0 {
		return ErrJumlahTidakValid
	}
	if jumlah > s.kuota {
		return fmt.Errorf("%w: tersedia %d, diminta %d", ErrKuotaTidakCukup, s.kuota, jumlah)
	}

	s.kuota -= jumlah
	return nil
}

// SeminarDaring meng-embed SesiSeminar. Method dan field yang dipromosikan dapat diakses
// melalui SeminarDaring, tetapi SeminarDaring bukan subtype SesiSeminar.
type SeminarDaring struct {
	SesiSeminar
	jumlahModul int
}

// NewSeminarDaring memvalidasi data SeminarDaring dan data SesiSeminar yang di-embed.
func NewSeminarDaring(judul string, biayaPendaftaran int64, kuota, jumlahModul int) (*SeminarDaring, error) {
	if jumlahModul <= 0 {
		return nil, errors.New("jumlah modul harus lebih dari nol")
	}

	sesi, err := NewSesiSeminar(judul, biayaPendaftaran, kuota)
	if err != nil {
		return nil, err
	}

	return &SeminarDaring{
		SesiSeminar: *sesi,
		jumlahModul: jumlahModul,
	}, nil
}

func (d *SeminarDaring) JumlahModul() int { return d.jumlahModul }

// Label milik SeminarDaring men-shadow Label yang dipromosikan dari SesiSeminar.
func (d *SeminarDaring) Label() string {
	return fmt.Sprintf("%s (%d modul)", d.SesiSeminar.Judul(), d.jumlahModul)
}

// SeminarLuring menyimpan SesiSeminar sebagai field biasa, bukan embedding.
type SeminarLuring struct {
	sesi           SesiSeminar
	kapasitasRuang int
}

// NewSeminarLuring memvalidasi data SeminarLuring dan data SesiSeminar yang disimpan sebagai field.
func NewSeminarLuring(judul string, biayaPendaftaran int64, kuota, kapasitasRuang int) (*SeminarLuring, error) {
	if kapasitasRuang < 1 {
		return nil, errors.New("kapasitas ruang minimal 1")
	}

	sesi, err := NewSesiSeminar(judul, biayaPendaftaran, kuota)
	if err != nil {
		return nil, err
	}

	return &SeminarLuring{
		sesi:           *sesi,
		kapasitasRuang: kapasitasRuang,
	}, nil
}

func (l *SeminarLuring) KapasitasRuang() int { return l.kapasitasRuang }

// Karena SesiSeminar adalah field biasa, method berikut perlu diteruskan secara eksplisit.
func (l *SeminarLuring) Label() string {
	return l.sesi.Label()
}

func (l *SeminarLuring) Info() string {
	return l.sesi.Info()
}

func (l *SeminarLuring) KuotaTersedia() int {
	return l.sesi.KuotaTersedia()
}

func (l *SeminarLuring) Daftar(jumlah int) error {
	return l.sesi.Daftar(jumlah)
}