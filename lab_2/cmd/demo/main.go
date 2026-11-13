package main

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"

	"lab2/number"
	"lab2/primality"
	"lab2/rsa"
	"lab2/wiener"
)

func main() {
	if err := demoNumbers(); err != nil {
		fatal(err)
	}
	if err := demoPrimality(); err != nil {
		fatal(err)
	}
	if err := demoRSA(); err != nil {
		fatal(err)
	}
	if err := demoWiener(); err != nil {
		fatal(err)
	}
	fmt.Println("\nГотово.")
}

func demoNumbers() error {
	fmt.Println("=== Задание 1: теоретико-числовой сервис ===")
	svc := number.NewService()

	a, b := big.NewInt(48), big.NewInt(18)
	gcd := svc.GCD(a, b)
	fmt.Printf("НОД(%s, %s) = %s\n", a, b, gcd)
	if gcd.Cmp(big.NewInt(6)) != 0 {
		return fmt.Errorf("НОД: получено %s", gcd)
	}

	g, x, y := svc.EGCD(a, b)
	fmt.Printf("Расширенный алгоритм Евклида: %s*%s + %s*%s = %s\n", a, x, b, y, g)
	combo := new(big.Int).Add(new(big.Int).Mul(a, x), new(big.Int).Mul(b, y))
	if g.Cmp(big.NewInt(6)) != 0 || combo.Cmp(g) != 0 {
		return fmt.Errorf("соотношение Безу не выполнено")
	}

	bg := svc.BinaryGCD(big.NewInt(-84), big.NewInt(18))
	fmt.Printf("Бинарный НОД(-84, 18) = %s\n", bg)
	if bg.Cmp(big.NewInt(6)) != 0 {
		return fmt.Errorf("бинарный НОД: получено %s", bg)
	}

	pow, err := svc.ModPow(big.NewInt(2), big.NewInt(10), big.NewInt(1000))
	if err != nil {
		return err
	}
	fmt.Printf("2^10 mod 1000 = %s\n", pow)
	if pow.Cmp(big.NewInt(24)) != 0 {
		return fmt.Errorf("модульное возведение: получено %s", pow)
	}

	leg, err := svc.Legendre(big.NewInt(3), big.NewInt(5))
	if err != nil {
		return err
	}
	jac, err := svc.Jacobi(big.NewInt(7), big.NewInt(15))
	if err != nil {
		return err
	}
	fmt.Printf("Символ Лежандра (3/5) = %s\n", leg)
	fmt.Printf("Символ Якоби (7/15) = %s\n", jac)
	if leg.Cmp(big.NewInt(-1)) != 0 || jac.Cmp(big.NewInt(-1)) != 0 {
		return fmt.Errorf("символы: Лежандр %s, Якоби %s", leg, jac)
	}

	n := big.NewInt(10)
	def, err := svc.EulerPhiDefinition(n)
	if err != nil {
		return err
	}
	fac, err := svc.EulerPhiFactorization(n)
	if err != nil {
		return err
	}
	dft, err := svc.EulerPhiDFT(n)
	if err != nil {
		return err
	}
	lam, err := svc.Carmichael(big.NewInt(15))
	if err != nil {
		return err
	}
	fmt.Printf("φ(10): определение %s, разложение %s, ДПФ %s\n", def, fac, dft)
	fmt.Printf("λ(15) = %s\n", lam)
	if def.Cmp(big.NewInt(4)) != 0 || fac.Cmp(def) != 0 || dft.Cmp(def) != 0 || lam.Cmp(big.NewInt(4)) != 0 {
		return fmt.Errorf("функции Эйлера или Кармайкла")
	}
	return nil
}

func demoPrimality() error {
	fmt.Println("\n=== Задание 2: вероятностные тесты простоты ===")
	svc := number.NewService()
	tests := []primality.Test{
		primality.NewFermat(svc),
		primality.NewSolovayStrassen(svc),
		primality.NewMillerRabin(svc),
	}
	names := []string{"Ферма", "Соловей–Штрассен", "Миллер–Рабин"}
	const minProb = 0.999999

	bigPrime, _ := new(big.Int).SetString("1000000000000037", 10)
	values := []*big.Int{
		big.NewInt(1),
		big.NewInt(4),
		big.NewInt(9),
		big.NewInt(25),
		big.NewInt(97),
		bigPrime,
	}
	wantPrime := []bool{false, false, false, false, true, true}

	fmt.Printf("Минимальная вероятность простоты: %g\n", minProb)
	fmt.Printf("%-22s %-18s %-18s %s\n", "Число", names[0], names[1], names[2])
	for i, n := range values {
		marks := make([]string, len(tests))
		for j, test := range tests {
			prime, err := test.IsPrime(n, minProb)
			if err != nil {
				return err
			}
			if prime != wantPrime[i] {
				return fmt.Errorf("%s(%s) = %v, ожидалось простое=%v", names[j], n, prime, wantPrime[i])
			}
			if prime {
				marks[j] = "простое"
			} else {
				marks[j] = "составное"
			}
		}
		fmt.Printf("%-22s %-18s %-18s %s\n", n, marks[0], marks[1], marks[2])
	}
	return nil
}

func demoRSA() error {
	root, err := findTestdata()
	if err != nil {
		return err
	}
	outDir := filepath.Join(root, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	if err := generateMedia(root); err != nil {
		return err
	}

	random := make([]byte, 4096)
	if _, err := rand.Read(random); err != nil {
		return err
	}
	files := []string{
		"sample.txt",
		"rbtree_allocator.go",
		"rbtree_allocator_test.go",
		"tone.wav",
		"image.ppm",
		"clip.y4m",
	}

	for _, kind := range []rsa.PrimalityTest{rsa.Fermat, rsa.SolovayStrassen, rsa.MillerRabin} {
		prefix := rsaPrefix(kind)
		fmt.Printf("\n=== Задание 3: RSA, %s, псевдослучайные байты ===\n", kind)
		svc, err := rsa.NewService(kind, 0.99, 64)
		if err != nil {
			return err
		}
		if err := showKey(svc); err != nil {
			return err
		}
		if err := runRSABytes(prefix, svc, random, outDir); err != nil {
			return err
		}
		fmt.Printf("\n=== Задание 3: RSA, %s, файлы ===\n", kind)
		if err := runRSAFiles(prefix, svc, files, root, outDir); err != nil {
			return err
		}
	}
	return nil
}

func showKey(svc *rsa.Service) error {
	key := svc.Key()
	fmt.Printf("p = %s\n", key.P)
	fmt.Printf("q = %s\n", key.Q)
	fmt.Printf("n = %s\n", key.N)
	fmt.Printf("e = %s\n", key.E)
	fmt.Printf("d = %s\n", key.D)
	if !rsa.FermatSafe(key.P, key.Q, svc.BitLength()) {
		return fmt.Errorf("ключ уязвим к атаке Ферма")
	}
	if !rsa.WienerSafe(key.D, key.N) {
		return fmt.Errorf("ключ уязвим к атаке Винера")
	}
	fmt.Println("Запас от атаки Ферма и атаки Винера выполнен.")
	return nil
}

func rsaPrefix(kind rsa.PrimalityTest) string {
	switch kind {
	case rsa.Fermat:
		return "rsa-fermat"
	case rsa.SolovayStrassen:
		return "rsa-solovay-strassen"
	case rsa.MillerRabin:
		return "rsa-miller-rabin"
	default:
		return "rsa"
	}
}

func runRSABytes(prefix string, svc *rsa.Service, plain []byte, outDir string) error {
	enc, err := svc.Encrypt(plain)
	if err != nil {
		return err
	}
	dec, err := svc.Decrypt(enc)
	if err != nil {
		return err
	}
	ok := bytes.Equal(plain, dec)
	mark := "OK"
	if !ok {
		mark = "FAIL"
	}
	if err := os.WriteFile(filepath.Join(outDir, prefix+"-random-4096.bin"), enc, 0o644); err != nil {
		return err
	}
	fmt.Printf("  %s  cipher=%d байт\n", mark, len(enc))
	if !ok {
		return fmt.Errorf("rsa: расшифрование случайных байт не совпало")
	}
	return nil
}

func runRSAFiles(prefix string, svc *rsa.Service, files []string, root, outDir string) error {
	for _, name := range files {
		path := filepath.Join(root, name)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fmt.Printf("\n-- %s (%d байт) --\n", name, len(data))
		enc, err := svc.Encrypt(data)
		if err != nil {
			return err
		}
		dec, err := svc.Decrypt(enc)
		if err != nil {
			return err
		}
		encPath := filepath.Join(outDir, prefix+"."+name+".enc")
		decPath := filepath.Join(outDir, prefix+"."+name+".dec")
		if err := os.WriteFile(encPath, enc, 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(decPath, dec, 0o644); err != nil {
			return err
		}
		mark := "OK"
		if !bytes.Equal(data, dec) {
			mark = "FAIL"
			fmt.Printf("  %s\n", mark)
			return fmt.Errorf("rsa: %s не совпал после расшифрования", name)
		}
		fmt.Printf("  %s\n", mark)
	}
	return nil
}

func findTestdata() (string, error) {
	candidates := []string{
		filepath.Join("..", "lab_1", "testdata"),
		filepath.Join("lab_1", "testdata"),
		"testdata",
		filepath.Join("..", "testdata"),
	}
	for _, c := range candidates {
		sample := filepath.Join(c, "sample.txt")
		if st, err := os.Stat(sample); err == nil && !st.IsDir() {
			return filepath.Abs(c)
		}
	}
	return "", fmt.Errorf("testdata directory not found")
}

func generateMedia(root string) error {
	if err := os.WriteFile(filepath.Join(root, "rbtree_allocator_test.go"), rbtreeTestSource, 0o644); err != nil {
		return err
	}
	if err := writeWAV(filepath.Join(root, "tone.wav"), 440, 0.4); err != nil {
		return err
	}
	if err := writePPM(filepath.Join(root, "image.ppm"), 32, 24); err != nil {
		return err
	}
	return writeY4M(filepath.Join(root, "clip.y4m"), 16, 16, 4)
}

func writeWAV(path string, freq float64, seconds float64) error {
	const sampleRate = 8000
	n := int(seconds * sampleRate)
	data := make([]byte, n)
	for i := 0; i < n; i++ {
		s := math.Sin(2 * math.Pi * freq * float64(i) / sampleRate)
		data[i] = byte(128 + 80*s)
	}
	buf := &bytes.Buffer{}
	buf.WriteString("RIFF")
	binary.Write(buf, binary.LittleEndian, uint32(36+len(data)))
	buf.WriteString("WAVEfmt ")
	binary.Write(buf, binary.LittleEndian, uint32(16))
	binary.Write(buf, binary.LittleEndian, uint16(1))
	binary.Write(buf, binary.LittleEndian, uint16(1))
	binary.Write(buf, binary.LittleEndian, uint32(sampleRate))
	binary.Write(buf, binary.LittleEndian, uint32(sampleRate))
	binary.Write(buf, binary.LittleEndian, uint16(1))
	binary.Write(buf, binary.LittleEndian, uint16(8))
	buf.WriteString("data")
	binary.Write(buf, binary.LittleEndian, uint32(len(data)))
	buf.Write(data)
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func writePPM(path string, w, h int) error {
	var b bytes.Buffer
	fmt.Fprintf(&b, "P6\n%d %d\n255\n", w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			b.WriteByte(byte(x * 255 / w))
			b.WriteByte(byte(y * 255 / h))
			b.WriteByte(80)
		}
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func writeY4M(path string, w, h, frames int) error {
	var b bytes.Buffer
	fmt.Fprintf(&b, "YUV4MPEG2 W%d H%d F10:1 Ip A1:1 Cmono\n", w, h)
	frame := make([]byte, w*h)
	for f := 0; f < frames; f++ {
		b.WriteString("FRAME\n")
		for i := range frame {
			frame[i] = byte((i + f*13) % 256)
		}
		b.Write(frame)
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func demoWiener() error {
	fmt.Println("\n=== Задание 4: атака Винера ===")
	numbers := number.NewService()
	p, q := big.NewInt(1009), big.NewInt(1013)
	n := new(big.Int).Mul(p, q)
	phi := new(big.Int).Mul(big.NewInt(1008), big.NewInt(1012))
	d := big.NewInt(5)
	e, err := numbers.ModInverse(d, phi)
	if err != nil {
		return err
	}
	fmt.Printf("Уязвимая пара: n = %s, e = %s, секретное d = %s\n", n, e, d)

	svc := wiener.NewService()
	if err := runAttack(svc, e, n, d, phi); err != nil {
		return err
	}

	fmt.Println("\nСгенерированная уязвимая пара (32-битные простые):")
	key, err := svc.GenerateVulnerable(32)
	if err != nil {
		return err
	}
	fmt.Printf("n = %s\ne = %s\nсекретное d = %s\n", key.N, key.E, key.D)
	return runAttack(svc, key.E, key.N, key.D, key.Phi)
}

func runAttack(svc *wiener.Service, e, n, wantD, wantPhi *big.Int) error {
	res, err := svc.Attack(e, n)
	if err != nil {
		return err
	}
	fmt.Printf("Найденное d = %s\n", res.D)
	fmt.Printf("φ(n) = %s\n", res.Phi)
	fmt.Printf("Подходящие дроби e/n (%d):\n", len(res.Convergents))
	for i, c := range res.Convergents {
		fmt.Printf("  %2d: %s/%s\n", i+1, c.Num, c.Den)
	}
	if res.D.Cmp(wantD) != 0 || res.Phi.Cmp(wantPhi) != 0 {
		return fmt.Errorf("атака вернула d=%s phi=%s", res.D, res.Phi)
	}
	return nil
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

var rbtreeTestSource = []byte(`package rbtreealloc

import "testing"

func TestAllocAndLayout(t *testing.T) {
	a := NewAllocator(1024)
	off, ok := a.Alloc(64)
	if !ok {
		t.Fatalf("alloc 64 failed")
	}
	if off != 0 {
		t.Fatalf("first block offset %d, want 0", off)
	}
	off2, ok := a.Alloc(128)
	if !ok {
		t.Fatalf("alloc 128 failed")
	}
	if off2 == off {
		t.Fatalf("overlapping allocations")
	}
}
`)
