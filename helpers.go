package authgateway

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"time"

	"github.com/google/uuid"
)

// GenerateCertificate generates a self-signed certificate for the given Common Name
func GenerateCertificate(cn string) ([]byte, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err!= nil {
		return nil, err
	}

	notBefore := time.Now()
	notAfter := notBefore.Add(365 * 24 * time.Hour)

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName: cn,
		},
		DNSNames: []string{cn},
		NotBefore: notBefore,
		NotAfter:  notAfter,
		IsCA:      true,
	}

	certBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if err!= nil {
		return nil, err
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certBytes})
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey)})

	return certPEM, nil
}

// GenerateToken generates a JWT token for the given user ID
func GenerateToken(userId string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": time.Now().Add(30 * time.Minute).Unix(),
		"sub": userId,
	})

	return token.SignedString([]byte("secret"))
}

// ValidateToken validates a JWT token
func ValidateToken(token string) (string, error) {
	_, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC);!ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte("secret"), nil
	})

	if err!= nil {
		return "", err
	}

	claims, ok := err.Claims.(jwt.MapClaims)
	if!ok ||!claims.VerifyExpiresAt(time.Now().Unix(), true) {
		return "", err
	}

	return claims["sub"].(string), nil
}

// GetLocalIP returns the local IP address
func GetLocalIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err!= nil {
		return "", err
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok &&!ipnet.IP.IsLoopback() {
			if ipnet.IP.To4()!= nil {
				return ipnet.IP.String(), nil
			}
		}
	}

	return "", fmt.Errorf("no local IP address found")
}

// GenerateUUID generates a random UUID
func GenerateUUID() string {
	return uuid.New().String()
}