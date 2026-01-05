package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fatih/color"
	"github.com/tarm/serial"
)

func main() {
	flag.CommandLine.Init(filepath.Base(os.Args[0]), flag.ExitOnError)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "%s\n\n", "AT Command Serial Terminal")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	comPort := flag.String("com", "COM11", "COM端口号")
	baud := flag.Int("baud", 115200, "波特率")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	sOpts := RunOptions{Port: *comPort, Baud: *baud}
	if err := Run(ctx, sOpts); err != nil {
		fmt.Printf("\r%s\n", err.Error())
		os.Exit(1)
	}
}

type RunOptions struct {
	Port string
	Baud int
}

func Run(ctx context.Context, options RunOptions) (err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	c := &serial.Config{Name: options.Port, Baud: options.Baud, ReadTimeout: time.Second * 3}
	s, e := serial.OpenPort(c)
	if err = e; err != nil {
		return
	}
	defer s.Close()

	fmt.Printf("connected, port: %s, baud: %d\n\n", options.Port, options.Baud)

	var sSend = func(data []byte) (err error) {
		if len(data) == 0 {
			return
		}
		_, err = s.Write(append(data, []byte("\r\n")...))
		return
	}

	wait := &sync.WaitGroup{}

	// \033[1A

	//input
	wait.Go(func() {
		fmt.Print(color.YellowString(">>: "))
		for scan := bufio.NewScanner(os.Stdin); scan.Scan(); {
			switch input := scan.Text(); input {
			case "exit", "quit", "q", "bye", "close":
				cancel()
				return
			case "cls", "clear":
				fmt.Println("\033[H\033[2J")
				fmt.Print(color.YellowString(">>: "))
			default:
				if input != "" {
					err := sSend([]byte(input))
					if err != nil {
						fmt.Printf("\r%s\n", color.RedString("<<: %s (%T[%d])", time.Now().Format("03:04:05.000PM"), err, err))
						fmt.Printf("%s\n\n", color.RedString(strings.TrimSpace(err.Error())))
					}
				}
				fmt.Print(color.YellowString(">>: "))
			}
		}
	})

	//output
	wait.Go(func() {
		buf := make([]byte, 1024)
		for {
			select {
			case <-ctx.Done():
				return
			default:
				n, e := s.Read(buf)
				if err = e; err != nil && err != syscall.Errno(995) {
					fmt.Printf("\r%s\n", color.RedString("<<: %s (%T[%d])", time.Now().Format("03:04:05.000PM"), err, err))
					fmt.Printf("%s\n\n", color.RedString(strings.TrimSpace(err.Error())))
				}
				if n > 0 {
					fmt.Printf("\r%s\n", color.CyanString("<<: %s (bytes: %d)", time.Now().Format("03:04:05.000PM"), n))
					fmt.Printf("%s\n\n", strings.TrimSpace(string(buf[:n])))
					fmt.Print(color.YellowString(">>: "))
				}
			}
		}
	})

	//wait close
	wait.Go(func() {
		<-ctx.Done()
		s.Close()
	})

	wait.Wait()

	fmt.Printf("\ndisconnected\n")
	time.Sleep(time.Second)
	return nil
}
