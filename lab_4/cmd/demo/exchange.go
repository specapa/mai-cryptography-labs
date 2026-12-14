package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"lab4/diffiehellman"
)

const demoMessage = "Diffie-Hellman between two Go processes"

func runExchange() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, executable, "exchange-peer")
	command.Stderr = os.Stderr

	toPeer, err := command.StdinPipe()
	if err != nil {
		return err
	}
	defer toPeer.Close()
	fromPeer, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	defer fromPeer.Close()

	if err := command.Start(); err != nil {
		return err
	}
	exchangeErr := confirmExchange(toPeer, fromPeer, command.Process.Pid)
	if exchangeErr != nil {
		cancel()
	}
	waitErr := command.Wait()
	if exchangeErr != nil {
		return exchangeErr
	}
	return waitErr
}

func confirmExchange(toPeer io.Writer, fromPeer io.Reader, peerPID int) error {
	encoder, decoder := json.NewEncoder(toPeer), json.NewDecoder(fromPeer)
	keys, err := exchangeKeys(encoder, decoder)
	if err != nil {
		return err
	}
	sessions, err := makeSessions(keys)
	if err != nil {
		return err
	}
	plain := []byte(demoMessage)
	for _, session := range sessions {
		request, err := session.encrypt(plain)
		if err != nil {
			return err
		}
		if err := encoder.Encode(request); err != nil {
			return fmt.Errorf("send %s ciphertext: %w", session.name, err)
		}
		var response encryptedMessage
		if err := decoder.Decode(&response); err != nil {
			return fmt.Errorf("receive %s ciphertext: %w", session.name, err)
		}
		echo, err := session.decrypt(response)
		if err != nil {
			return err
		}
		if !bytes.Equal(plain, echo) {
			return fmt.Errorf("%s round trip returned different plaintext", session.name)
		}
		fmt.Printf("%s-CBC round trip verified between processes %d and %d (%d ciphertext bytes)\n",
			session.name, os.Getpid(), peerPID, len(request.Ciphertext))
	}
	return nil
}

func runExchangePeer(fromParent io.Reader, toParent io.Writer) error {
	encoder, decoder := json.NewEncoder(toParent), json.NewDecoder(fromParent)
	keys, err := exchangeKeys(encoder, decoder)
	if err != nil {
		return err
	}
	sessions, err := makeSessions(keys)
	if err != nil {
		return err
	}
	for _, session := range sessions {
		var request encryptedMessage
		if err := decoder.Decode(&request); err != nil {
			return fmt.Errorf("receive %s ciphertext: %w", session.name, err)
		}
		plain, err := session.decrypt(request)
		if err != nil {
			return err
		}
		response, err := session.encrypt(plain)
		if err != nil {
			return err
		}
		if err := encoder.Encode(response); err != nil {
			return fmt.Errorf("send %s ciphertext: %w", session.name, err)
		}
	}
	return nil
}

func exchangeKeys(encoder *json.Encoder, decoder *json.Decoder) (diffiehellman.Keys, error) {
	exchange, err := diffiehellman.NewExchange()
	if err != nil {
		return diffiehellman.Keys{}, err
	}
	if err := encoder.Encode(exchange.PublicKey()); err != nil {
		return diffiehellman.Keys{}, fmt.Errorf("send public key: %w", err)
	}
	var peer []byte
	if err := decoder.Decode(&peer); err != nil {
		return diffiehellman.Keys{}, fmt.Errorf("receive public key: %w", err)
	}
	return exchange.SharedKeys(peer)
}
