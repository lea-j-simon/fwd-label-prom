package main
import ("encoding/csv"; "fmt"; "io"; "os")
func main() {
	r, prev := csv.NewReader(os.Stdin), ""
	for {
		rec, err := r.Read()
		if err == io.EOF { break }
		if err != nil || len(rec) < 2 || rec[0] == prev { continue }
		prev = rec[0]
		fmt.Printf("k8s_fwd_label_ok{svc=%q} %s\n", rec[0], rec[1])
	}
}