// notes/ is its own module so that the review notes stay out of
// sukramj.dev/go-hamapping's module zip: the go command leaves a directory
// holding a go.mod out of the enclosing module (decision 91, owner
// decision 111).
module sukramj.dev/go-hamapping/notes

go 1.27.4
