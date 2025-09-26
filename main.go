package main

import "fmt"

type Node struct {
	Values int
	Right  *Node
	Left   *Node
}

type BinTree struct {
	Central *Node
}

//Программа для взаимодейсвия с бинарным деревом

func main() {
	var choise int
	var tree BinTree

	tree = BinTree{}
	var bufer int

	for {

		fmt.Println("Выберите действие:")
		fmt.Println("1 - создать узел")
		fmt.Println("2 - удалить узел")
		fmt.Println("3 - найти узел")
		fmt.Scan(&choise)

		switch choise {
		case 1:
			fmt.Println("укажите значение")
			fmt.Scan(&bufer)

			fmt.Println(tree.Insert(bufer))
		case 2:
			fmt.Println("укажите значение")
			fmt.Scan(&bufer)
			fmt.Println(tree.Delete(bufer))
		case 3:
			fmt.Println("укажите значение")
			fmt.Scan(&bufer)
			//fmt.Println(tree.Search(bufer))
			fmt.Println(tree.Central.Values)
			fmt.Println(tree.Central.Left)
			fmt.Println(tree.Central.Right)
		default:
			fmt.Println("За меня придурка не держи")

		}

	}
}

func NewNode(value int) *Node {
	return &Node{Values: value}
}

func (t *BinTree) Insert(value int) bool {

	newNode := &Node{Values: value}

	if t.Central == nil {
		t.Central = newNode
		return true
	}

	curent := t.Central
	parent := t.Central

	for {
		parent = curent
		if value < curent.Values {
			curent = curent.Left

			if curent == nil {
				parent.Left = curent
				t.Central.Left = NewNode(value)
				return true
			}

		} else {
			curent = curent.Right
			if curent == nil {
				parent.Right = curent
				t.Central.Right = NewNode(value)
				return true
			}
		}

	}
	//return false
}

func (t *BinTree) Search(value int) *Node {

	tree := t.Central

	if t.Central == nil {
		return nil
	}
	for {
		if value == tree.Values {
			return tree
		} else if value < tree.Values {
			tree = tree.Left
		} else {
			tree = tree.Right
		}
		if tree == nil {
			return nil
		}
	}
}

func (t *BinTree) Delete(value int) bool {

	tree := t.Central

	if t.Central == nil {
		return false
	}

	currenct := t.Central
	parent := t.Central
	var is_minimal bool

	for {
		if value == tree.Values {
			break

		} else if value < tree.Values {
			is_minimal = true
			parent = currenct
			currenct = tree.Left

		} else {
			is_minimal = false
			parent = currenct
			currenct = tree.Right
		}
		if currenct == nil {
			return false
		}

		if currenct.Left == nil {
			if currenct == t.Central {
				t.Central = currenct.Right
			} else {
				if is_minimal {
					parent.Left = currenct.Right
				} else {
					parent.Right = currenct.Right
				}
			}
			//return true
		} else if currenct.Right == nil {
			if currenct == t.Central {
				t.Central = currenct.Left
			} else {
				if is_minimal {
					parent.Left = currenct.Left
				} else {
					parent.Right = currenct.Left
				}
			}
		} else {
			minimalnode := currenct.Right
			minimalnodeparent := currenct

			for minimalnode.Left != nil {
				minimalnodeparent = minimalnode
				minimalnode = minimalnode.Left
			}
			currenct.Values = minimalnode.Values

			if minimalnode == currenct.Right {
				currenct.Right = nil
			} else {
				minimalnodeparent.Left = minimalnode.Right
			}
		}

		if currenct.Left == nil && currenct.Right == nil {
			if currenct == t.Central {
				t.Central = nil
			} else {
				if is_minimal {
					parent.Left = nil
				} else {
					parent.Right = nil
				}
			}
		}
	}
	return true
}
