package rbac

default allow = false

allow = true {
	user_has_role(input.user, input.permission)
}

user_has_role(user, permission) {
	role := data.roles[_]
	role.users[_] == user
	role.permissions[_] == permission
}
