package main

func DeferOrder() (out []string) {
	defer func() { out = append(out, "a") }()
	defer func() { out = append(out, "b") }()
	defer func() { out = append(out, "c") }()
	return
}
