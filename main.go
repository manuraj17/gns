package main

import (
	"bytes"
	"encoding/binary"

	// "encoding/gob"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

//	type DNSHeader struct {
//		Id              int
//		Flags           int
//		Num_questions   int
//		Num_answers     int
//		Num_authorities int
//		Num_additions   int
//	}
//
//	func NewDNSHeader(id int, flags int, n_q int, n_an int, n_au int, n_ad int) DNSHeader {
//		return DNSHeader{
//			Id:              id,
//			Flags:           flags,
//			Num_questions:   n_q,
//			Num_answers:     n_an,
//			Num_authorities: n_au,
//			Num_additions:   n_ad,
//		}
//	}
type DNSQuestion struct {
	Name   []byte
	Type_  uint16
	Class_ uint16
}

type DNSHeader struct {
	ID             uint16
	Flags          uint16
	NumQuestions   uint16
	NumAdditionals uint16
	NumAuthorities uint16
	NumAnswers     uint16
}

func headerToBytes(header DNSHeader) ([]byte, error) {
	buf := new(bytes.Buffer)
	err := binary.Write(buf, binary.BigEndian, header)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func questionToBytes(question DNSQuestion) ([]byte, error) {
	buf := new(bytes.Buffer)
	err := binary.Write(buf, binary.BigEndian, [2]uint16{question.Type_, question.Class_})
	if err != nil {
		return nil, err
	}
	return append(question.Name, buf.Bytes()...), nil
}

func encodeDnsName(name string) string {
	result := ""
	for _, j := range strings.Split(name, ".") {
		result += fmt.Sprintf("%d%s", len(j), j)
	}

	return result + "0"
}

func encodeDnsNameInBytes(name string) []byte {
	output := encodeDnsName(name)
	return []byte(output)
}

const TYPE_A = 1
const CLASS_IN = 1

func randInt(min int, max int) int {
	return min + rand.Intn(max-min)
}

// def build_query(domain_name, record_type):
//
//	name = encode_dns_name(domain_name)
//	id = random.randint(0, 65535)
//	RECURSION_DESIRED = 1 << 8
//	header = DNSHeader(id=id, num_questions=1, flags=RECURSION_DESIRED)
//	question = DNSQuestion(name=name, type_=record_type, class_=CLASS_IN)
//	return header_to_bytes(header) + question_to_bytes(question)
func buildQuery(input string, record_type uint16) []byte {
	encodedName := encodeDnsNameInBytes(input)
	source := rand.NewSource(time.Now().UnixNano())
	rng := rand.New(source)
	rand.Seed(time.Now().UnixNano())
	id := rng.Intn(65535) + 0
	recursion_desired := 1 << 8
	header := DNSHeader{ID: uint16(id), NumQuestions: 1, Flags: uint16(recursion_desired)}
	question := DNSQuestion{Name: encodedName, Type_: record_type, Class_: CLASS_IN}

	headerBytes, err := headerToBytes(header)
	check(err)

	questionBytes, err := questionToBytes(question)
	check(err)

	x := make([]byte, len(headerBytes)+len(questionBytes))

	x = append(x, headerBytes...)
	x = append(x, questionBytes...)

	return x
}

func main() {
	header := DNSHeader{0x1314, 0, 1, 0, 0, 0}
	b, err := headerToBytes(header)
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println(b)

	for _, byte := range b {
		fmt.Printf("\\x%02x", byte)
	}
	fmt.Println()
	input := "google.com"

	for _, byte := range encodeDnsNameInBytes(input) {
		fmt.Printf("\\x%02x", byte)
	}
	fmt.Println()
}
