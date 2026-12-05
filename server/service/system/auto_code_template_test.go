package system

import (
	"context"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
)

func TestAutoCodePreviewRejectsUnknownPackage(t *testing.T) {
	generatorFixture(t)
	_, err := AutoCodeTemplate.Preview(context.Background(), request.AutoCode{Package: "missing"})
	if err == nil {
		t.Fatal("preview must require a known package")
	}
}
