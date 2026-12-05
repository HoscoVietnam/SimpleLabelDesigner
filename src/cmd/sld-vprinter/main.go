package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	listen := flag.String("listen", ":9100", "TCP listen address")
	out := flag.String("out", "jobs", "directory for captured raw jobs")
	once := flag.Bool("once", false, "exit after the first job")
	speed := flag.Float64("speed-mm-s", 0, "simulate media speed in mm/s (0 = unlimited)")
	labelLen := flag.Float64("label-length-mm", 0, "label length for speed simulation")
	gap := flag.Float64("gap-mm", 2, "gap between labels for speed simulation")
	flag.Parse()

	var jobDelay time.Duration
	if *speed > 0 && *labelLen > 0 {
		seconds := (*labelLen + *gap) / *speed
		jobDelay = time.Duration(seconds * float64(time.Second))
	}

	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "create output: %v\n", err)
		os.Exit(1)
	}
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		fmt.Fprintf(os.Stderr, "listen: %v\n", err)
		os.Exit(1)
	}
	defer ln.Close()
	fmt.Printf("SLD virtual printer listening on %s\n", *listen)
	if jobDelay > 0 {
		fmt.Printf("simulating %.0f mm/s: %s per label (%.2f labels/s)\n",
			*speed, jobDelay.Round(time.Millisecond), float64(time.Second)/float64(jobDelay))
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "accept: %v\n", err)
			continue
		}
		handle(conn, *out)
		if jobDelay > 0 {
			time.Sleep(jobDelay)
		}
		if *once {
			return
		}
	}
}

func handle(conn net.Conn, out string) {
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	data, err := io.ReadAll(conn)
	if err != nil {
		fmt.Printf("job read error: %v\n", err)
		return
	}
	if len(data) == 0 {
		fmt.Println("empty job ignored")
		return
	}
	name := fmt.Sprintf("job-%d.bin", time.Now().UnixNano())
	path := filepath.Join(out, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		fmt.Printf("write %s: %v\n", path, err)
		return
	}
	fmt.Printf("captured %d bytes → %s (%s)\n", len(data), path, detect(data))
}

func detect(data []byte) string {
	s := strings.TrimSpace(string(data[:min(len(data), 64)]))

	switch {
	case strings.HasPrefix(s, "^XA"):
		return "ZPL"
	case strings.HasPrefix(s, "SIZE"), strings.Contains(s, "BITMAP"):
		return "TSPL"
	default:
		return "unknown"
	}
}
