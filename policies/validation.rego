package validation

default valid = false

valid = true {
	input.username != ""
	input.email != ""
	contains(input.email, "@")
	input.age >= 18
	input.age <= 120
}

