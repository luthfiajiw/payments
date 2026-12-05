package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool membuat connection pool untuk database di dsn, dan memeriksa
// database bisa dijangkau sebelum mengembalikannya.
func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres: parse dsn: %w", err)
	}

	// Menjaga minimal 2 koneksi tetap terbuka (warm) meskipun aplikasi sedang sepi,
	// sehingga request pertama tidak terkena latensi pembuatan koneksi baru.
	cfg.MinConns = 2
	// Membatasi maksimal 10 koneksi aktif bersamaan ke database
	// agar PostgreSQL tidak kewalahan saat terjadi lonjakan trafik.
	cfg.MaxConns = 10
	// Setiap koneksi wajib didaur ulang (ditutup dan diganti baru) setelah berumur 1 jam
	// untuk mencegah memory leak atau koneksi menggantung di sisi server DB.
	cfg.MaxConnLifetime = time.Hour
	// Menambahkan variasi acak hingga 5 menit pada umur koneksi.
	// Tujuannya agar seluruh koneksi tidak mati dan reconnect secara bersamaan di detik yang sama (thundering herd).
	cfg.MaxConnLifetimeJitter = 5 * time.Minute
	// Jika ada koneksi menganggur (di atas batas MinConns) selama 15 menit,
	// koneksi tersebut ditutup untuk menghemat resource.
	cfg.MaxConnIdleTime = 15 * time.Minute
	// Setiap 30 detik, pgxpool mengecek kesehatan koneksi yang menganggur di latar belakang
	// dan membuang koneksi yang sudah terputus oleh jaringan/firewall.
	cfg.HealthCheckPeriod = 30 * time.Second
	// Batas waktu maksimal 5 detik saat membuka koneksi baru ke PostgreSQL sebelum dianggap gagal.
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("postgres: create pool %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres: ping %w", err)
	}

	return pool, nil
}
