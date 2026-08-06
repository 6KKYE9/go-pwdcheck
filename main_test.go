package main

import "testing"

func TestStrongPassword(t *testing.T) {
	// "Abcdefgh1234!@#$" 长度 15，含 4 类
	r := evaluate("Abcdefgh1234!@#$")
	if r.score < 6 || r.level == "弱" {
		t.Fatalf("强密码不应判弱: score=%d level=%s", r.score, r.level)
	}
	if r.kinds != 4 {
		t.Fatalf("应识别 4 类字符, got %d", r.kinds)
	}
}

func TestWeakShort(t *testing.T) {
	r := evaluate("abc")
	if r.level != "弱" {
		t.Fatalf("短密码应判弱, got %s", r.level)
	}
	if r.kinds >= 3 {
		t.Fatalf("单类密码 kinds 应 <3, got %d", r.kinds)
	}
}

func TestRepeating(t *testing.T) {
	if !isRepeating("aaa") {
		t.Fatal("aaa 应判定为重复")
	}
	if isRepeating("abc") {
		t.Fatal("abc 不应判定为重复")
	}
}
