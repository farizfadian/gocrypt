// Command gocrypt-cli provides a command-line tool for encrypting and decrypting values.
//
// Usage:
//
//	gocrypt-cli encrypt -p <password> -v <value>
//	gocrypt-cli decrypt -p <password> -v <encrypted_value>
//	gocrypt-cli encrypt-file -p <password> -i <input_file> -o <output_file>
//
// Environment variable GOCRYPT_PASSWORD can be used instead of -p flag.
//
// Made with ❤️ from Claude AI for Golang developers who need Jasypt.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/farizfadian/gocrypt"
)

const version = "1.0.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "encrypt":
		encryptCmd(os.Args[2:])
	case "decrypt":
		decryptCmd(os.Args[2:])
	case "encrypt-file":
		encryptFileCmd(os.Args[2:])
	case "decrypt-file":
		decryptFileCmd(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("gocrypt-cli version %s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`gocrypt-cli - Jasypt-like encryption for Go configurations

Made with ❤️ from Claude AI for Golang developers who need Jasypt

Usage:
  gocrypt-cli <command> [options]

Commands:
  encrypt       Encrypt a single value
  decrypt       Decrypt a single value
  encrypt-file  Encrypt all values in a file
  decrypt-file  Decrypt all ENC(...) values in a file
  version       Show version information

Options:
  -p, --password    Encryption password (or set GOCRYPT_PASSWORD env var)
  -v, --value       Value to encrypt/decrypt
  -i, --input       Input file path
  -o, --output      Output file path
  --no-prefix       Don't wrap encrypted value with ENC(...)
  --jasypt          Use Jasypt-compatible algorithm (PBEWithMD5AndDES)
  --jasypt-strong   Use the family's strong algorithm (PBKDF2 + AES-256-CBC).
                    Java Jasypt cannot read it.

Examples:
  # Encrypt a database password
  gocrypt-cli encrypt -p mySecret -v "db_password123"
  
  # Decrypt a value
  gocrypt-cli decrypt -p mySecret -v "ENC(base64encodedvalue)"
  
  # Encrypt values in a .env file
  gocrypt-cli encrypt-file -p mySecret -i .env.plain -o .env.encrypted
  
  # Use Jasypt-compatible encryption
  gocrypt-cli encrypt -p mySecret -v "secret" --jasypt

Environment Variables:
  GOCRYPT_PASSWORD  Password for encryption/decryption`)
}

func getPassword(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}
	return os.Getenv("GOCRYPT_PASSWORD")
}

// Encryptor interface for common encrypt/decrypt operations
type Encryptor interface {
	Encrypt(plaintext string) (string, error)
	EncryptWithPrefix(plaintext string) (string, error)
	Decrypt(encoded string) (string, error)
	DecryptPrefixed(value string) (string, error)
	DecryptAllInString(input string) (string, error)
}

func createEncryptor(password string, useJasypt, useJasyptStrong bool) (Encryptor, error) {
	if useJasypt {
		return gocrypt.NewJasyptEncryptor(password)
	}
	if useJasyptStrong {
		return gocrypt.NewJasyptStrongEncryptor(password)
	}
	return gocrypt.NewEncryptor(password)
}

func encryptCmd(args []string) {
	fs := flag.NewFlagSet("encrypt", flag.ExitOnError)
	password := fs.String("p", "", "Encryption password")
	fs.StringVar(password, "password", "", "Encryption password")
	value := fs.String("v", "", "Value to encrypt")
	fs.StringVar(value, "value", "", "Value to encrypt")
	noPrefix := fs.Bool("no-prefix", false, "Don't wrap with ENC(...)")
	jasypt := fs.Bool("jasypt", false, "Use Jasypt-compatible algorithm")
	jasyptStrong := fs.Bool("jasypt-strong", false, "Use the family's strong algorithm (Java Jasypt cannot read it)")
	fs.Parse(args)

	pwd := getPassword(*password)
	if pwd == "" {
		fmt.Fprintln(os.Stderr, "Error: password is required (-p or GOCRYPT_PASSWORD)")
		os.Exit(1)
	}

	if *value == "" {
		fmt.Fprintln(os.Stderr, "Error: value is required (-v)")
		os.Exit(1)
	}

	enc, err := createEncryptor(pwd, *jasypt, *jasyptStrong)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	var result string
	if *noPrefix {
		result, err = enc.Encrypt(*value)
	} else {
		result, err = enc.EncryptWithPrefix(*value)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(result)
}

func decryptCmd(args []string) {
	fs := flag.NewFlagSet("decrypt", flag.ExitOnError)
	password := fs.String("p", "", "Encryption password")
	fs.StringVar(password, "password", "", "Encryption password")
	value := fs.String("v", "", "Value to decrypt")
	fs.StringVar(value, "value", "", "Value to decrypt")
	jasypt := fs.Bool("jasypt", false, "Use Jasypt-compatible algorithm")
	jasyptStrong := fs.Bool("jasypt-strong", false, "Use the family's strong algorithm (Java Jasypt cannot read it)")
	fs.Parse(args)

	pwd := getPassword(*password)
	if pwd == "" {
		fmt.Fprintln(os.Stderr, "Error: password is required (-p or GOCRYPT_PASSWORD)")
		os.Exit(1)
	}

	if *value == "" {
		fmt.Fprintln(os.Stderr, "Error: value is required (-v)")
		os.Exit(1)
	}

	enc, err := createEncryptor(pwd, *jasypt, *jasyptStrong)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	var result string
	if gocrypt.IsEncrypted(*value) {
		result, err = enc.DecryptPrefixed(*value)
	} else {
		result, err = enc.Decrypt(*value)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(result)
}

func encryptFileCmd(args []string) {
	fs := flag.NewFlagSet("encrypt-file", flag.ExitOnError)
	password := fs.String("p", "", "Encryption password")
	fs.StringVar(password, "password", "", "Encryption password")
	input := fs.String("i", "", "Input file path")
	fs.StringVar(input, "input", "", "Input file path")
	output := fs.String("o", "", "Output file path")
	fs.StringVar(output, "output", "", "Output file path")
	jasypt := fs.Bool("jasypt", false, "Use Jasypt-compatible algorithm")
	jasyptStrong := fs.Bool("jasypt-strong", false, "Use the family's strong algorithm (Java Jasypt cannot read it)")
	fs.Parse(args)

	pwd := getPassword(*password)
	if pwd == "" {
		fmt.Fprintln(os.Stderr, "Error: password is required (-p or GOCRYPT_PASSWORD)")
		os.Exit(1)
	}

	if *input == "" {
		fmt.Fprintln(os.Stderr, "Error: input file is required (-i)")
		os.Exit(1)
	}

	enc, err := createEncryptor(pwd, *jasypt, *jasyptStrong)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	inFile, err := os.Open(*input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening input file: %v\n", err)
		os.Exit(1)
	}
	defer inFile.Close()

	var outWriter *os.File
	if *output == "" || *output == "-" {
		outWriter = os.Stdout
	} else {
		outWriter, err = os.Create(*output)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
			os.Exit(1)
		}
		defer outWriter.Close()
	}

	scanner := bufio.NewScanner(inFile)
	for scanner.Scan() {
		line := scanner.Text()

		// Process lines with KEY=VALUE format
		if strings.Contains(line, "=") && !strings.HasPrefix(strings.TrimSpace(line), "#") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				key := parts[0]
				value := strings.Trim(parts[1], `"'`)

				// Encrypt the value if not already encrypted
				if !gocrypt.IsEncrypted(value) && value != "" {
					encrypted, err := enc.EncryptWithPrefix(value)
					if err != nil {
						fmt.Fprintf(os.Stderr, "Error encrypting %s: %v\n", key, err)
						os.Exit(1)
					}
					fmt.Fprintf(outWriter, "%s=%s\n", key, encrypted)
					continue
				}
			}
		}

		fmt.Fprintln(outWriter, line)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}
}

func decryptFileCmd(args []string) {
	fs := flag.NewFlagSet("decrypt-file", flag.ExitOnError)
	password := fs.String("p", "", "Encryption password")
	fs.StringVar(password, "password", "", "Encryption password")
	input := fs.String("i", "", "Input file path")
	fs.StringVar(input, "input", "", "Input file path")
	output := fs.String("o", "", "Output file path")
	fs.StringVar(output, "output", "", "Output file path")
	jasypt := fs.Bool("jasypt", false, "Use Jasypt-compatible algorithm")
	jasyptStrong := fs.Bool("jasypt-strong", false, "Use the family's strong algorithm (Java Jasypt cannot read it)")
	fs.Parse(args)

	pwd := getPassword(*password)
	if pwd == "" {
		fmt.Fprintln(os.Stderr, "Error: password is required (-p or GOCRYPT_PASSWORD)")
		os.Exit(1)
	}

	if *input == "" {
		fmt.Fprintln(os.Stderr, "Error: input file is required (-i)")
		os.Exit(1)
	}

	enc, err := createEncryptor(pwd, *jasypt, *jasyptStrong)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	inFile, err := os.Open(*input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening input file: %v\n", err)
		os.Exit(1)
	}
	defer inFile.Close()

	var outWriter *os.File
	if *output == "" || *output == "-" {
		outWriter = os.Stdout
	} else {
		outWriter, err = os.Create(*output)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
			os.Exit(1)
		}
		defer outWriter.Close()
	}

	scanner := bufio.NewScanner(inFile)
	for scanner.Scan() {
		line := scanner.Text()

		// Decrypt all ENC(...) values in the line
		decrypted, _ := enc.DecryptAllInString(line)
		fmt.Fprintln(outWriter, decrypted)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}
}
