package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"strconv"

	"fmt"
	"math/rand"
	"strings"
)

const (
	TYPE_A   = 1
	CLASS_IN = 1
	TYPE_NS  = 2
)

type DNSQuestion struct {
	Name   string
	Type_  uint16
	Class_ uint16
}

func (q *DNSQuestion) encodeName() ([]byte, error) {
	var buffer bytes.Buffer

	for _, label := range strings.Split(q.Name, ".") {
		if len(label) > 63 {
			return nil, fmt.Errorf("label %s is too long", label)
		}

		buffer.WriteByte(uint8(len(label)))
		buffer.WriteString(label)
	}

	buffer.WriteByte(0)

	return buffer.Bytes(), nil
}

func (q *DNSQuestion) encode() ([]byte, error) {
	buf := new(bytes.Buffer)
	err := binary.Write(buf, binary.BigEndian, [2]uint16{q.Type_, q.Class_})
	if err != nil {
		return nil, err
	}
	encodedName, err := q.encodeName()
	check(err)
	return append(encodedName, buf.Bytes()...), nil
}

// //////////////////////////////////////////////////////////////////////////////
type DNSHeader struct {
	ID             uint16
	Flags          uint16
	NumQuestions   uint16
	NumAdditionals uint16
	NumAuthorities uint16
	NumAnswers     uint16
}

func (h *DNSHeader) encode() ([]byte, error) {
	buf := new(bytes.Buffer)
	err := binary.Write(buf, binary.BigEndian, h)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Parsing
//
//	+---------------------+
//	|        Header       |
//	+---------------------+
//	|       Question      | the question for the name server
//	+---------------------+
//	|        Answer       | RRs answering the question
//	+---------------------+
//	|      Authority      | RRs pointing toward an authority
//	+---------------------+
//	|      Additional     | RRs holding additional information
//	+---------------------+
//
// //////////////////////////////////////////////////////////////////////////////
type DNSRecord struct {
	// Name []byte
	Name string
	// A, AAAA, MX, NS, TXT, etc (encoded as an integer)
	Type_  uint16
	Class_ uint16
	Ttl    uint16
	// the record’s content, like the IP addres
	data []byte
}

func parseDNSHeader(response *bytes.Reader) (DNSHeader, error) {
	// DNS Header size is 12
	const headerSize = 12
	buff := make([]byte, headerSize)

	_, err := response.Read(buff)
	check(err)

	header := DNSHeader{
		ID:             binary.BigEndian.Uint16(buff[:2]),
		Flags:          binary.BigEndian.Uint16(buff[2:4]),
		NumQuestions:   binary.BigEndian.Uint16(buff[4:6]),
		NumAnswers:     binary.BigEndian.Uint16(buff[6:8]),
		NumAuthorities: binary.BigEndian.Uint16(buff[8:10]),
		NumAdditionals: binary.BigEndian.Uint16(buff[10:]),
	}

	return header, nil
}

// func decodeNameSimple(response *bytes.Reader) string {
// 	parts := []string{}

// 	length, err := response.ReadByte()
// 	check(err)

// 	for length != 0 {
// 		// fmt.Printf("Length: %d\n", length)
// 		nextPart := make([]byte, length)
// 		_, err := response.Read(nextPart)
// 		check(err)

// 		parts = append(parts, string(nextPart))

// 		length, err = response.ReadByte()
// 		check(err)
// 	}

// 	return strings.Join(parts, ".")
// }

func decodeCompressedName(length byte, response *bytes.Reader) ([]byte, error) {
	nextByte, err := response.ReadByte()
	check(err)

	pointerBytes := []byte{length & 0b0011_1111, nextByte}
	pointer := binary.BigEndian.Uint16(pointerBytes)

	currentPos, err := response.Seek(0, io.SeekCurrent)
	check(err)

	_, err = response.Seek(int64(pointer), io.SeekStart)
	check(err)

	result, err := decodeName(response)
	check(err)

	_, err = response.Seek(currentPos, io.SeekStart)
	check(err)

	return []byte(result), nil
}

func decodeName(response *bytes.Reader) (string, error) {
	parts := []string{}

	l, err := response.ReadByte()

	if err != nil {
		return "", fmt.Errorf("failed to read first byte: %w", err)
	}

	for l != 0 {
		if (l & 0b1100_0000) > 0 {
			var nextPart []byte
			nextPart, err = decodeCompressedName(l, response)
			check(err)
			parts = append(parts, string(nextPart))
			break
		} else {
			buff := make([]byte, l)
			_, err := response.Read(buff)
			check(err)
			parts = append(parts, string(buff))
		}

		l, err = response.ReadByte()
		check(err)
	}

	return strings.Join(parts, "."), nil
}

func parseDNSQuestion(response *bytes.Reader) (DNSQuestion, error) {
	// decode name
	// name := decodeNameSimple(response)
	name, err := decodeName(response)
	check(err)
	// type
	rest := make([]byte, 4)
	_, err = response.Read(rest)
	check(err)
	// class
	// ttl
	return DNSQuestion{
		Name:   string(name),
		Type_:  binary.BigEndian.Uint16(rest[:2]),
		Class_: binary.BigEndian.Uint16(rest[2:]),
	}, nil
}

func parseRecord(response *bytes.Reader) (DNSRecord, error) {
	name, err := decodeName(response)
	check(err)
	// fmt.Println("Parsed name")
	// fmt.Println(name)

	metaData := make([]byte, 10)
	_, err = response.Read(metaData)
	check(err)

	// fmt.Println(metaData[0:])

	data_len := binary.BigEndian.Uint16(metaData[8:])
	// fmt.Println("Data length: ", data_len)
	// data := make([]byte, data_len)
	// _, err = response.Read(data)
	// check(err)

	type_ := binary.BigEndian.Uint16(metaData[:2])
	// fmt.Println("Type: ", type_)

	data := make([]byte, data_len)
	var result []byte

	if type_ == TYPE_NS {
		r, err := (decodeName(response))
		check(err)
		result = []byte(r)
	} else {
		_, err = response.Read(data)
		check(err)

		if type_ == TYPE_A {
			result = []byte(toIPString(data))
		}
	}

	return DNSRecord{
		Name:   name,
		Type_:  type_,
		Class_: binary.BigEndian.Uint16(metaData[2:4]),
		Ttl:    binary.BigEndian.Uint16(metaData[4:8]),
		data:   result,
	}, nil
}

// //////////////////////////////////////////////////////////////////////////////
type DNSPacket struct {
	Header      DNSHeader
	Questions   []DNSQuestion
	Answers     []DNSRecord
	Authorities []DNSRecord
	Additionals []DNSRecord
}

func parseDNSPacket(response *bytes.Reader) (DNSPacket, error) {
	header, err := parseDNSHeader(response)
	check(err)

	questions := make([]DNSQuestion, header.NumQuestions)

	for i := 0; i < len(questions); i++ {
		q, err := parseDNSQuestion(response)
		check(err)
		questions[i] = q
	}

	answers := make([]DNSRecord, header.NumAnswers)
	for i := 0; i < len(answers); i++ {
		a, err := parseRecord(response)
		check(err)
		answers[i] = a
	}

	authorities := make([]DNSRecord, header.NumAuthorities)
	for i := 0; i < len(authorities); i++ {
		a, err := parseRecord(response)
		check(err)
		authorities[i] = a
	}

	additionals := make([]DNSRecord, header.NumAdditionals)
	for i := 0; i < len(additionals); i++ {
		a, err := parseRecord(response)
		check(err)
		additionals[i] = a
	}

	return DNSPacket{
		Header:      header,
		Questions:   questions,
		Answers:     answers,
		Authorities: authorities,
		Additionals: additionals,
	}, nil
}

// //////////////////////////////////////////////////////////////////////////////
func check(err error) {
	if err != nil {
		panic(err)
	}
}

type Query struct {
	domain string
}

func NewQuery(domain string) Query {
	return Query{domain: domain}
}

func (q *Query) buildQuery(qtype uint16) ([]byte, error) {
	id := uint16(rand.Intn(65535))

	header := DNSHeader{
		ID:             id,
		Flags:          1 << 8,
		NumQuestions:   1,
		NumAdditionals: 0,
		NumAuthorities: 0,
		NumAnswers:     0,
	}

	question := DNSQuestion{
		Name:   q.domain,
		Type_:  qtype,
		Class_: CLASS_IN,
	}

	headerBytes, err := header.encode()
	check(err)

	questionBytes, err := question.encode()
	check(err)

	return append(headerBytes, questionBytes...), nil
}

func buildQuery(domain string, qtype uint16) ([]byte, error) {
	id := uint16(rand.Intn(65535))

	header := DNSHeader{
		ID:             id,
		Flags:          0,
		NumQuestions:   1,
		NumAdditionals: 0,
		NumAuthorities: 0,
		NumAnswers:     0,
	}

	question := DNSQuestion{
		Name:   domain,
		Type_:  qtype,
		Class_: CLASS_IN,
	}

	headerBytes, err := header.encode()
	check(err)

	questionBytes, err := question.encode()
	check(err)

	return append(headerBytes, questionBytes...), nil
}

func generateConn(ipAddress string) *net.UDPConn {
	UDPAddr, err := net.ResolveUDPAddr("udp", ipAddress+":53")
	check(err)

	conn, err := net.DialUDP("udp", nil, UDPAddr)
	check(err)

	return conn
}

func toIPString(data []byte) string {
	result := make([]string, len(data))

	for i, b := range data {
		result[i] = strconv.Itoa(int(b))
	}

	return strings.Join(result, ".")
	// return net.IP(data).String()
}

func lookup(domain string) string {
	conn := generateConn("8.8.8.8")
	defer conn.Close()

	query := NewQuery(domain)

	message, err := query.buildQuery(1)
	check(err)

	_, err = conn.Write(message)
	check(err)

	buffer := make([]byte, 1024)
	_, _, err = conn.ReadFromUDP(buffer)
	check(err)

	response := bytes.NewReader(buffer)

	r, e := parseDNSPacket(response)
	check(e)
	return toIPString(r.Answers[0].data)
}

func sendQuery(ipAddress string, domain string, recordType uint16) (DNSPacket, error) {
	conn := generateConn(ipAddress)
	defer conn.Close()

	query := NewQuery(domain)

	message, err := query.buildQuery(1)
	if err != nil {
		return DNSPacket{}, err
	}

	_, err = conn.Write(message)
	if err != nil {
		return DNSPacket{}, err
	}

	buffer := make([]byte, 1024)
	_, _, err = conn.ReadFromUDP(buffer)
	if err != nil {
		return DNSPacket{}, err
	}

	response := bytes.NewReader(buffer)

	r, e := parseDNSPacket(response)
	check(e)
	if e != nil {
		return DNSPacket{}, e
	}

	return r, nil
}

func getAnswer(p DNSPacket) string {
	for _, p := range p.Answers {
		if p.Type_ == TYPE_A {
			return string(p.data)
		}
	}

	return ""
}

func getNameserverIp(p DNSPacket) string {
	for _, p := range p.Additionals {
		if p.Type_ == TYPE_A {
			return string(p.data)
		}
	}

	return ""
}

func getNameserver(p DNSPacket) string {
	for _, p := range p.Authorities {
		if p.Type_ == TYPE_NS {
			return string(p.data)
		}
	}

	return ""
}

func resolve(domainName string, recordType uint16) (string, error) {
	nameserver := "198.41.0.4"

	for {
		fmt.Printf("Querying %s for %s\n", nameserver, domainName)
		response, err := sendQuery(nameserver, domainName, recordType)
		if err != nil {
			return "", err
		}

		if ip := getAnswer(response); ip != "" {
			return ip, nil
		} else if nsIp := getNameserverIp(response); nsIp != "" {
			nameserver = nsIp
		} else if nsDomain := getNameserver(response); nsDomain != "" {
			nameserver, err = resolve(nsDomain, TYPE_A)
			if err != nil {
				return "", err
			}
		} else {
			return "", fmt.Errorf("couldn't resolve")
		}

	}
}

func main() {
	// domains := []string{
	// 	"recurse.com",
	// 	"metafilter.com",
	// 	"example.com",
	// 	"www.facebook.com",
	// }

	// for _, d := range domains {
	// 	fmt.Printf("%s -> %s\n", d, lookup(d))
	// }

	// result := sendQuery("8.8.8.8", "example.com", TYPE_A)
	// fmt.Printf("%+v\n", result.Answers[0])

	ip, err := resolve("twitter.com", TYPE_A)
	check(err)
	fmt.Println(ip)
}
