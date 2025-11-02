package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"example.com/pm/internal/config"
	"example.com/pm/internal/packager"
	"example.com/pm/internal/repo"
	"example.com/pm/internal/sshx"
)

func main() {

	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	// читаем подкоманду
	sub := os.Args[1]
	switch sub {
	case "create":
		runCreate(os.Args[2:])
	case "update":
		runUpdate(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Println("Usage:")
	fmt.Println("  pm create <packet.json|yaml> [ssh flags]")
	fmt.Println("  pm update <packages.json|yaml> [ssh flags]")
}

// флаги SSH общие для обеих команд
func addSSHFlags(fs *flag.FlagSet, o *sshx.Options) {
	fs.StringVar(&o.Host, "ssh-host", "", "host:port")
	fs.StringVar(&o.User, "ssh-user", "", "ssh user")
	fs.StringVar(&o.Pass, "ssh-pass", os.Getenv("PM_SSH_PASS"), "ssh pass")
	fs.StringVar(&o.KeyPath, "ssh-key", "", "path to private key")
	fs.StringVar(&o.RemoteDir, "remote-dir", "", "remote dir")
}

func runCreate(args []string) {
	fs := flag.NewFlagSet("create", flag.ExitOnError)
	var out string
	var confPath string
	var withSSH bool
	var ssh sshx.Options
	fs.StringVar(&out, "out", "./dist", "output dir for archives")
	fs.BoolVar(&withSSH, "ssh", false, "upload via SSH")
	addSSHFlags(fs, &ssh)
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Println("create: path to packet.json|yaml is required")
		fs.Usage()
		os.Exit(2)
	}
	confPath = fs.Arg(0)

	pkt, err := config.LoadPacket(confPath)
	if err != nil {
		fail("load packet", err)
	}

	// создаём архив .tar.gz
	archivePath, err := packager.CreateArchive(pkt, out)
	if err != nil {
		fail("create archive", err)
	}
	fmt.Println("created:", archivePath)

	// при необходимости загружаем по SSH
	if withSSH {
		if err := mustSSH(&ssh); err != nil {
			fail("ssh opts", err)
		}
		client, sftp, err := sshx.Dial(ssh)
		if err != nil {
			fail("ssh dial", err)
		}
		defer client.Close()
		defer sftp.Close()
		if err := sshx.UploadFile(sftp, archivePath, ssh.RemoteDir); err != nil {
			fail("upload", err)
		}
		fmt.Println("uploaded to:", ssh.RemoteDir)
	}
}

// обработчик update
func runUpdate(args []string) {
	fs := flag.NewFlagSet("update", flag.ExitOnError)
	var out string
	var confPath string
	var ssh sshx.Options
	addSSHFlags(fs, &ssh)
	fs.StringVar(&out, "out", "./out", "unpack dir")
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Println("update: path to packages.json|yaml is required")
		fs.Usage()
		os.Exit(2)
	}
	confPath = fs.Arg(0)

	// читаем список пакетов для обновления
	want, err := config.LoadPackages(confPath)
	if err != nil {
		fail("load packages", err)
	}

	// проверяем SSH настройки
	if err := mustSSH(&ssh); err != nil {
		fail("ssh opts", err)
	}

	// коннектимся по SSH+SFTP
	client, sftp, err := sshx.Dial(ssh)
	if err != nil {
		fail("ssh dial", err)
	}
	defer client.Close()
	defer sftp.Close()

	// создаём менеджер репозитория
	r := repo.New(sftp, ssh.RemoteDir)

	// для каждого пакета выбираем лучшую версию и скачиваем
	for _, p := range want.Packages {
		best, err := r.Resolve(p.Name, p.Ver)
		if err != nil {
			fail("resolve", err)
		}
		if best == "" {
			fmt.Printf("no match for %s %q\n", p.Name, p.Ver)
			continue
		}
		local, err := r.Download(best, out)
		if err != nil {
			fail("download", err)
		}
		fmt.Println("downloaded:", local)

		if err := packager.UntarGz(local, out); err != nil {
			fail("untar", err)
		}
		fmt.Println("unpacked to:", out)
	}
}

// валидация SSH флагов
func mustSSH(o *sshx.Options) error {
	if o.Host == "" || o.User == "" || o.RemoteDir == "" {
		return errors.New("ssh-host, ssh-user, remote-dir are required")
	}
	if o.KeyPath == "" && o.Pass == "" {
		return errors.New("either ssh-key or ssh-pass must be set")
	}
	return nil
}

func fail(what string, err error) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", what, err)
	os.Exit(1)
}
