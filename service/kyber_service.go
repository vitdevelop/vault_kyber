package service

import (
	"errors"
	"sync"
	"vault_kyber/kyber"
)

type KyberService struct {
	keys sync.Map
}

func (s *KyberService) CreateKey(name string, scheme kyber.Type) error {
	keyData, err := kyber.New(scheme)
	if err != nil {
		return err
	}

	_, exists := s.keys.LoadOrStore(name, keyData)
	if exists {
		return errors.New("key already exists")
	}
	return nil
}

func (s *KyberService) Encrypt(name string, data string) (string, error) {
	key, err := s.getKeyByName(name)
	if err != nil {
		return "", err
	}

	encryptedData, err := key.Encrypt(data)
	if err != nil {
		return "", err
	}

	return encryptedData, nil
}

func (s *KyberService) Decrypt(name string, data string) (string, error) {
	key, err := s.getKeyByName(name)
	if err != nil {
		return "", err
	}

	decryptedData, err := key.Decrypt(data)
	if err != nil {
		return "", err
	}
	return decryptedData, nil
}

func (s *KyberService) getKeyByName(name string) (*kyber.Kyber, error) {
	key, exists := s.keys.Load(name)
	if !exists {
		return nil, errors.New("key not found")
	}
	return key.(*kyber.Kyber), nil
}

func (s *KyberService) ExistsKey(name string) bool {
	_, ok := s.keys.Load(name)
	return ok
}
