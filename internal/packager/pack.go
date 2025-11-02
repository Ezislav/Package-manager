package packager

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/pm/internal/config"
	"github.com/bmatcuk/doublestar/v4"
)

// CreateArchive собирает файлы по маскам и пишет tar.gz
func CreateArchive(pc *config.PacketConfig, outDir string) (string, error) {
	// нормализуем версию (добавляем .0 при необходимости)
	ver := normalizeSemver(pc.Ver)
	name := fmt.Sprintf("%s-%s.tar.gz", pc.Name, ver)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	full := filepath.Join(outDir, name)

	// создаём файл архива
	f, err := os.Create(full)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// оборачиваем в gzip и tar
	gz := gzip.NewWriter(f)
	defer gz.Close()
	tarw := tar.NewWriter(gz)
	defer tarw.Close()

	// проходим по таргетам и добавляем совпавшие файлы
	for _, raw := range pc.Targets {
		var t config.Target
		switch v := raw.(type) {
		case config.Target:
			t = v
		default:
			// сюда не попадём, т.к. нормализовано в LoadPacket
		}
		// находим файлы по маске (поддержка **)
		matches, err := doublestar.Glob(os.DirFS("."), t.Path)
		if err != nil {
			return "", err
		}
		for _, m := range matches {
			// пропускаем каталоги
			info, err := fsStat(m)
			if err != nil || info.IsDir() {
				continue
			}
			// исключение по паттерну, если задан
			if t.Exclude != "" {
				ok, _ := doublestar.PathMatch(t.Exclude, filepath.Base(m))
				if ok {
					continue
				}
			}
			// пишем файл в tar
			if err := addFile(tarw, m); err != nil {
				return "", err
			}
		}
	}

	return full, nil
}

// UntarGz распаковывает архив в каталог dst
func UntarGz(archivePath, dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		path := filepath.Join(dst, hdr.Name)
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			out, err := os.Create(path)
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			out.Close()
		default:
			// игнорируем иные типы
		}
	}
	return nil
}

// addFile добавляет один файл в tar
func addFile(tw *tar.Writer, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	// готовим заголовок tar
	hdr, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return err
	}
	// нормализуем имя (относительное)
	clean := strings.TrimPrefix(filepath.ToSlash(path), "./")
	hdr.Name = clean
	hdr.ModTime = info.ModTime().Round(time.Second)
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	// копируем данные
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer in.Close()
	_, err = io.Copy(tw, in)
	return err
}

// fsStat — обёртка для os.Stat c относительным путём
func fsStat(path string) (os.FileInfo, error) {
	return os.Stat(path)
}

// normalizeSemver добавляет .0 если нет патча
func normalizeSemver(v string) string {
	if strings.Count(v, ".") == 1 {
		return v + ".0"
	}
	return v
}
