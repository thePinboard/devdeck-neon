// Console-subsystem binary for Chrome and Edge native messaging.
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const office = "127.0.0.1:8766"

func main() {
	if len(os.Args) < 2 || os.Args[1] != "chrome-extension://phcffaalepldcdjoedeopehfnkiilmec/" {
		return
	}
	dir, e := os.UserConfigDir()
	if e == nil {
		nativeHost(filepath.Join(dir, "DevDeck"))
	}
}
func nativeHost(dir string) error {
	in := bufio.NewReader(os.Stdin)
	client := http.Client{Timeout: 1800 * time.Millisecond, Transport: &http.Transport{}, CheckRedirect: func(r *http.Request, v []*http.Request) error { return http.ErrUseLastResponse }}
	for {
		var n uint32
		if binary.Read(in, binary.LittleEndian, &n) != nil || n == 0 || n > 8192 {
			return nil
		}
		b := make([]byte, n)
		if _, e := io.ReadFull(in, b); e != nil {
			return nil
		}
		reply := []byte("{\"Status\":\"offline\"}")
		token, _ := os.ReadFile(filepath.Join(dir, "media-session"))
		req, _ := http.NewRequest("POST", "http://"+office+"/native", bytes.NewReader(b))
		req.Header.Set("X-Native", string(token))
		if res, e := client.Do(req); e == nil {
			if res.StatusCode == 403 {
				reply = []byte("{\"Status\":\"disabled\"}")
			}
			if res.StatusCode == 200 {
				reply, _ = io.ReadAll(io.LimitReader(res.Body, 4096))
			}
			res.Body.Close()
		}
		if binary.Write(os.Stdout, binary.LittleEndian, uint32(len(reply))) != nil {
			return nil
		}
		if _, e := os.Stdout.Write(reply); e != nil {
			return nil
		}
	}
}
