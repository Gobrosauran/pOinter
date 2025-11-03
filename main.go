package main

import "fmt"

func main() {
	numbs := 100
	var ptrs *int = &numbs
	fmt.Println("ptrs:", ptrs)
	fmt.Println("numbs:", numbs)
	if ptrs != nil {
		fmt.Println("Value at ptrs:", *ptrs)

	} else {
		fmt.Println("ptrs is nil, cannot dereference")

	}

	num2 := 50
	fmt.Println("Before:", num2)
	a(&num2)
	fmt.Println("After a:", num2)
	c(&num2)
	fmt.Println("After c:", num2)
	d(&num2)
	fmt.Println("After d:", num2)
	fmt.Println("Hello\nFriend!   ")
	potn := 42
	x := &potn
	*x = *x + 10
	fmt.Println(*x)

	nus := 100
	bar(nus)
	fmt.Println(nus)

	num1 := 10

	boo(&num1)
	fmt.Println(num1)

	ars := "Ars"
	ptr := &ars
	*ptr = "Arsgondon!"
	and := *ptr + "Ars daun!"
	fmt.Println(and)

	number := 10
	pointer := &number
	*pointer = 23
	foo(pointer)

}

func foo(xi *int) {

	fmt.Println(*xi)

	*xi = 45
	fmt.Println(*xi)
}

func bar(y int) {
	y = 67
	fmt.Println(y)
}

func boo(z *int) {
	*z = 12
	fmt.Println(*z)

}

func a(b *int) {
	*b = 90
	fmt.Println("Inside a:", *b)
	fmt.Println(*b)

}

func c(s *int) {
	d(s)
	*s = 100
	fmt.Println("Inside c:", *s)
	fmt.Println(*s)
}
func d(t *int) {
	*t = 200
	fmt.Println("Inside d:", *t)

	fmt.Println(*t)
}
