package main

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

type server struct {
	Host        string     `toml:"host"`
	Port        string     `toml:"port"`
	User        string     `toml:"user"`
	Password    string     `toml:"password"`
	PortForward string     `toml:"port_forward"`
	Databases   []database `toml:"databases"`
}

func connectToServers(servers []server) []func() error {
	closeFnCh := make(chan func() error, 0)

	var wg *sync.WaitGroup
	for _, server := range servers {
		wg.Add(1)
		go createSSHConns(wg.Done, server, closeFnCh)
	}

	go func() {
		wg.Wait()
		close(closeFnCh)
	}()

	var closeFns []func() error
	for closeFn := range closeFnCh {
		closeFns = append(closeFns, closeFn)
	}

	return closeFns
}

func createSSHConns(
	done func(),
	server server,
	clientCh chan<- func() error,
) {
	defer done()

	if server.Host == "" || server.Host == "localhost" || server.Host == "127.0.0.1" {
		return
	}

	remoteAddress := fmt.Sprintf("%s:%s", server.Host, server.Port)
	client, err := ssh.Dial("tcp", remoteAddress, &ssh.ClientConfig{
		User: server.User,
		Auth: []ssh.AuthMethod{
			ssh.Password(server.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	})
	if err != nil {
		slog.With(err).Error("creating port forward")
	}

	clientCh <- client.Close
	go createPortForward(client, server.PortForward, remoteAddress)
}

func createPortForward(client *ssh.Client, port string, remoteAddress string) {
	listener, err := net.Listen("tcp", port)
	if err != nil {
		slog.With(err).Error(fmt.Sprintf("create listener on port %s", port))
		return
	}
	defer listener.Close()

	for {
		localConn, err := listener.Accept()
		if err != nil {
			slog.With(err).Warn(fmt.Sprintf("accepting connection on port %s", port))
			continue
		}

		remoteConn, err := client.Dial("tcp", remoteAddress)
		if err != nil {
			slog.With(err).Warn(fmt.Sprintf("dialing remote address %s", remoteAddress))
			continue
		}

		go forwardConn(localConn, remoteConn)
	}
}

func forwardConn(local, remote net.Conn) {
	defer local.Close()
	defer remote.Close()

	go func() {
		if _, err := io.Copy(local, remote); err != nil {
			slog.With(err).Error("forwarding data from remote to local")
		}
	}()
	go func() {
		if _, err := io.Copy(remote, local); err != nil {
			slog.With(err).Error("forwarding data from local to remote")
		}
	}()
}
