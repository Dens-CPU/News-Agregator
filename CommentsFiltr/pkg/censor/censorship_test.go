package censorship_test

import (
	censorship "FirstMicroserviceApp/CommentsFiltr/pkg/censor"
	"testing"
)

func TestCensor(t *testing.T) {
	str := "Hello,zxcvbnm"
	got := censorship.Censor(str)
	want := false
	if got != want {
		t.Errorf("Ошибка.Ожидали %v, получили %v", want, got)
	}
}
