package main

import (
	"edges/app"
	"edges/download"
	"edges/link"
	"edges/platform"
	"edges/state"
	"edges/updater"
	"embed"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

//go:embed panel/*.html panel/*.js panel/*.css panel/*.png panel/notices.txt
var panel embed.FS

var windowsSHA256 string

func init() {
	runtime.LockOSThread()
}
func main() {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	dir = filepath.Join(dir, "Glidepair")
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	d, err := state.Open(dir)
	if err != nil {
		log.Fatal(err)
	}
	s := app.New(d, runtime.GOOS == "darwin", filepath.Join(home, "Downloads", "Glidepair Inbox"), filepath.Join(dir, "receipts"))
	s.Updates = updater.New(dir, !d.Get().DisableUpdates)
	if runtime.GOOS == "darwin" {
		if executable, e := os.Executable(); e == nil {
			s.Download = download.New(filepath.Join(filepath.Dir(executable), "..", "Resources", "Glidepair.exe"), windowsSHA256)
		}
	}
	files, _ := fs.Sub(panel, "panel")
	if s.Download != nil && len(os.Args) > 1 && os.Args[1] == "--share-windows" {
		if e := s.Download.Start(link.DownloadLAN()); e != nil {
			s.Network.Report(e.Error())
		}
	}
	ok, err := s.Panel(files, true)
	if err != nil {
		log.Fatal(err)
	}
	if !ok {
		return
	}
	s.Updates.Start()
	go func() {
		<-s.Quit
		if err := s.Shutdown(); err != nil {
			log.Print("Update installation failed: ", err)
		}
		os.Exit(0)
	}()
	go s.Tick()
	go s.ClipboardLoop()
	go func() {
		if e := s.Network.Run(); e != nil {
			s.Network.Report("Local port unavailable. Close the other copy of Glidepair.")
		}
	}()
	platform.MenuAddress(link.Addresses)
	platform.Menu(s.Menu)
	platform.Run(s.Physical)
}
