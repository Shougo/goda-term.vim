//go:build linux || darwin

package pty

import (
	"bufio"
	"testing"
)

// What is written at one end is read at the other.
func TestOpen(t *testing.T) {
	master, slave, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer master.Close()
	defer slave.Close()
	if _, err := slave.WriteString("out\n"); err != nil {
		t.Fatal(err)
	}
	// The terminal makes "\r\n" of the end of the line.
	if got, err := bufio.NewReader(master).ReadString('\n'); err != nil || got != "out\r\n" {
		t.Errorf("read %q, %v from the master", got, err)
	}
	if _, err := master.WriteString("in\n"); err != nil {
		t.Fatal(err)
	}
	if got, err := bufio.NewReader(slave).ReadString('\n'); err != nil || got != "in\n" {
		t.Errorf("read %q, %v from the slave", got, err)
	}
}
