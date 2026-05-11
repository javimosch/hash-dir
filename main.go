package main
import ("crypto/sha256";"fmt";"os";"path/filepath")
func main() {
	root := "."
	if len(os.Args) > 1 { root = os.Args[1] }
	fmt.Println("[")
	first := true
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() { return nil }
		data, err := os.ReadFile(path)
		if err != nil { return nil }
		h := sha256.Sum256(data)
		if !first { fmt.Println(",") }
		first = false
		fmt.Printf(`{"file":"%s","sha256":"%x","size":%d}`, path, h, info.Size())
		return nil
	})
	fmt.Println("\n]")
}
