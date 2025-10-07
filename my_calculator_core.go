package main

import "fmt"

func add(a, b, c, x, y, k int) int {
	return (a + b) * c * (x + y) * k
}

func main() {
	fmt.Println("||=================================================||")
    	fmt.Println("||()()()()()   ABCXYK  |CALCULATOR|v1.1.0()()()()()||")
    	fmt.Println("||=================================================||")
    	fmt.Println("||ПОДСТАВЬТЕ НУЖНЫЕ ВАМ ЗНАЧЕНИЯ: =-=-=-=-=-=-=-=> ||")
    	fmt.Println("||-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=>||")
    	fmt.Println("||(a + b) * c * (x + y) * k                        ||")
    	fmt.Println("||=================================================||")
    var a, b, c, x, y, k int
    	fmt.Println("||Введите  a  (=_= 2)                              ||")
	fmt.Scan(&a)
    	fmt.Println("||Введите  b   (=_= 2)                             ||")
	fmt.Scan(&b)
    	fmt.Println("||Введите  c    (=_= 2)                            ||")
	fmt.Scan(&c)
	fmt.Println("||Введите  x     (=_= 2)                           ||")
	fmt.Scan(&x)
	fmt.Println("||Введите  y      (=_= 2)                          ||")
	fmt.Scan(&y)
	fmt.Println("||Введите  k       (=_= 2)                         ||")
	fmt.Scan(&k)
		result := add(a, b, c, x, y, k)
    	fmt.Println("||-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-||")
    	fmt.Println("||Rезультат:", result,"    (O-O 2)                         ||")
    	fmt.Println("||-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-||")
    	fmt.Println("||Ждем вас с новыми значениями =)                  ||")
    	fmt.Println("||=================================================||")
}


