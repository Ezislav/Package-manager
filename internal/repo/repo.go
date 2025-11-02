package repo

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"example.com/pm/internal/sshx"
	"github.com/Masterminds/semver/v3"
	"github.com/pkg/sftp"
)

// Repo управляет простейшим "хранилищем" — каталогом на SFTP
// Имена файлов: <name>-<version>.tar.gz

type Repo struct {
	sftp *sftp.Client
	base string
}

func New(s *sftp.Client, base string) *Repo { return &Repo{sftp: s, base: base} }

var rx = regexp.MustCompile(`^(?P<name>.+)-(\d+\.\d+(?:\.\d+)?)\.tar\.gz$`)

func (r *Repo) Resolve(name, rangeExpr string) (string, error) {

	files, err := sshx.ListFiles(r.sftp, r.base)

	if err != nil {
		return "", err
	}

	var cand []*semver.Version
	var mapping = map[string]string{}
	for _, f := range files {
		bn := filepath.Base(f)
		m := rx.FindStringSubmatch(bn)
		if len(m) == 0 {
			continue
		}
		if m[1] != name {
			continue
		}
		ver := normalize(m[2])
		v, err := semver.NewVersion(ver)
		if err != nil {
			continue
		}
		cand = append(cand, v)
		mapping[v.String()] = f
	}

	if len(cand) == 0 {
		return "", nil
	}

	if strings.TrimSpace(rangeExpr) == "" {
		sort.Slice(cand, func(i, j int) bool {
			return cand[i].LessThan(cand[j])
		})
		best := cand[len(cand)-1].String()
		return mapping[best], nil
	}

	rng, err := semver.NewConstraint(rangeExpr)
	if err != nil {
		return "", err
	}
	var best *semver.Version
	for _, v := range cand {
		if rng.Check(v) {
			if best == nil || v.GreaterThan(best) {
				best = v
			}
		}
	}
	if best == nil {
		return "", nil
	}
	return mapping[best.String()], nil
}

// Download скачивает файл из репозитория
func (r *Repo) Download(remotePath, localDir string) (string, error) {
	return sshx.DownloadFile(r.sftp, remotePath, localDir)
}

func normalize(v string) string {
	if strings.Count(v, ".") == 1 {
		return v + ".0"
	}
	return v
}
