package acl

default allow = false

allow = true {
	input.method == "GET"
}

allow = true {
	input.method == "POST"
	input.user.is_admin == true
}

allow = true {
	input.method == "DELETE"
	input.user.is_admin == true
	input.user.department == "IT"
}
