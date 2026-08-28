package main

import  "fmt"

func main(){
	
	linguagens := [3]string{"go", "python", "java"}

	fmt.Println("lista original:", linguagens)

	linguagens[1] = "C++"

	fmt.Println("lista atualizada", linguagens)

	fmt.Println("total de linguagens no array:", len(linguagens))
	
}
