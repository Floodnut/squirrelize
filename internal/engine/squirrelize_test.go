package engine

import "testing"

func TestSquirrelizeLine(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "korean da", in: "배포가 끝났다", want: "배포가 끝났다람쥐"},
		{name: "english s", in: "Kubernetes", want: "Kubernetesquirrel"},
		{name: "english uppercase s", in: "DNS", want: "DNSquirrel"},
		{name: "korean default", in: "배포 완료", want: "배포 완료 다람쥐"},
		{name: "english default", in: "Deploy complete", want: "Deploy complete 다람쥐"},
		{name: "korean punctuation", in: "배포가 끝났다.", want: "배포가 끝났다람쥐."},
		{name: "english s punctuation", in: "DNS!", want: "DNSquirrel!"},
		{name: "default punctuation", in: "배포 완료.", want: "배포 완료 다람쥐."},
		{name: "already korean", in: "배포가 끝났다람쥐", want: "배포가 끝났다람쥐"},
		{name: "already english", in: "DNSquirrel", want: "DNSquirrel"},
		{name: "empty", in: "", want: ""},
		{name: "spaces", in: "   ", want: "   "},
		{name: "already default punctuation", in: "배포 완료 다람쥐.", want: "배포 완료 다람쥐."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SquirrelizeLine(tt.in)
			if got != tt.want {
				t.Fatalf("SquirrelizeLine(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestSquirrelizeLines(t *testing.T) {
	in := "DNS\n\n배포 완료.\r\n   \nDeploy complete"
	want := "DNSquirrel\n\n배포 완료 다람쥐.\r\n   \nDeploy complete 다람쥐"

	got := SquirrelizeLines(in)
	if got != want {
		t.Fatalf("SquirrelizeLines() = %q, want %q", got, want)
	}
}
