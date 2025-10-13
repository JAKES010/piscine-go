package piscine

// PointOne takes a pointer to an int and sets its value to 1
func PointOne(n *int) {
    *n = 1  // Dereference the pointer to set the value at the address to 1
}
