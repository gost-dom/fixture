package fixture

import (
	"fmt"
	"reflect"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

type Embedder struct {
	Embedded
}

func (e Embedder) Foo() string {
	return "Foo"
}

type Embedded struct {
	count int
}

func (e Embedded) Setup() {
	e.count++
}

func TestReflect(t *testing.T) {
	e := Embedder{}

	embedder := reflect.ValueOf(e)
	eSetup := embedder.MethodByName("Setup")

	assert.NotNil(t, eSetup)

	embedded := embedder.FieldByName("Embedded")
	assert.NotNil(t, embedded)
	embedSetup := embedded.MethodByName("Setup")
	assert.NotNil(t, embedSetup)

	fmt.Println("  --- Embedder ---")
	printMethods(embedder)
	fmt.Println("  --- Embedded ---")
	printMethods(embedded)

	// a, x := embedder.Type().MethodByName("Setup")
	// v, y := embedded.Type().MethodByName("Setup")
	//
	// fmt.Println(" --- Methods --- ", a, v, x, y)
	// fmt.Println(" --- Pointers --- \n", a.Func.Addr(), v.Func.Addr())
	// // fmt.Println("Path", a.PkgPath, v.PkgPath)
	// fmt.Println("For PC\n", runtime.FuncForPC(a.Func.Pointer()))
	//
	// // fmt.Printf(" *** Setup %v %v\n\n", embedSetup.Type(), eSetup.Type().MethodByName
	// fmt.Println("---")
	// assert.Equal(t, eSetup.Type(), embedSetup.Type())
	t.Error("Just logggin")
}

func printMethods(val reflect.Value) {
	typ := val.Type()
	for i := 0; i < typ.NumMethod(); i++ {
		met := typ.Method(i)
		p := met.Func.Pointer()
		f := runtime.FuncForPC(p)
		fn, _ := f.FileLine(f.Entry())
		fmt.Printf("Method (%d): %s - %s\n", met.Index, met.Name, fn)
	}
}
