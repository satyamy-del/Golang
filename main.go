package main

import (
	hello "company/01_Hello"
	variables "company/02_variables"
	function "company/03_function"
	condition "company/04_condition"
	loops "company/05_loops"
	swt "company/06_switch"
	arrays "company/07_arrays"
	slice "company/08_slices"
	variadic "company/09_variadic"
	mp "company/10_map"
	closure "company/11_closure"
	pointers "company/12_pointers"
	st "company/13_structs"
	methods "company/14_methods"
	interf "company/15_interface"
	"fmt"
)

func main() {
	fmt.Println("Starting the Go program...")
	hello.Hello()
	variables.Variables()
	function.Function()
	condition.Condition()
	loops.Loops()
	swt.Switch()
	arrays.Arrays()
	slice.Slices()
	variadic.Variadic()
	variadic.Variadic2()
	variadic.Variadic3()
	variadic.Variadic4()
	variadic.Variadic5()
	variadic.Variadic6()
	mp.Map()
	closure.Closure()
	closure.Closure2()
	pointers.Pointer()
	pointers.Pointer2()
	pointers.Pointer3()
	st.Structs()
	st.Structs2()
	st.Structs3()
	methods.Methods()
	methods.Methods2()
	methods.Methods3()
	interf.Interface()
	interf.Interface2()
	fmt.Println("Program has ended.")
}
