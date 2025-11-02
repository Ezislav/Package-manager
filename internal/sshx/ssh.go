package sshx

import (
	"fmt"
	"io"
	"os"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// Options — параметры SSH/SFTP подключения
type Options struct {
	Host      string
	User      string
	Pass      string
	KeyPath   string
	RemoteDir string
}

// Dial открывает SSH и SFTP
func Dial(o Options) (*ssh.Client, *sftp.Client, error) {
	cfg := &ssh.ClientConfig{
		User:            o.User,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	// пароль или ключ
	if o.KeyPath != "" {
		kb, err := os.ReadFile(o.KeyPath)
		if err != nil {
			return nil, nil, err
		}
		pk, err := ssh.ParsePrivateKey(kb)
		if err != nil {
			return nil, nil, err
		}
		cfg.Auth = []ssh.AuthMethod{ssh.PublicKeys(pk)}
	} else {
		cfg.Auth = []ssh.AuthMethod{ssh.Password(o.Pass)}
	}
	cli, err := ssh.Dial("tcp", o.Host, cfg)
	if err != nil {
		return nil, nil, err
	}
	sftpCli, err := sftp.NewClient(cli)
	if err != nil {
		cli.Close()
		return nil, nil, err
	}
	return cli, sftpCli, nil
}

// UploadFile загружает локальный файл в remoteDir
func UploadFile(s *sftp.Client, localPath, remoteDir string) error {
	in, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := s.MkdirAll(remoteDir); err != nil {
		return err
	}
	out, err := s.Create(remoteDir + "/" + filepathBase(localPath))
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// DownloadFile скачивает файл из remoteDir
func DownloadFile(s *sftp.Client, remotePath, localDir string) (string, error) {
	if err := os.MkdirAll(localDir, 0o755); err != nil {
		return "", err
	}
	in, err := s.Open(remotePath)
	if err != nil {
		return "", err
	}
	defer in.Close()
	local := localDir + "/" + filepathBase(remotePath)
	out, err := os.Create(local)
	if err != nil {
		return "", err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return "", err
	}
	return local, nil
}

// ListFiles перечисляет файлы каталога
func ListFiles(s *sftp.Client, remoteDir string) ([]string, error) {
	ents, err := s.ReadDir(remoteDir)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(ents))
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		out = append(out, fmt.Sprintf("%s/%s", remoteDir, e.Name()))
	}
	return out, nil
}

func filepathBase(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[i+1:]
		}
	}
	return p
}
