package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/open-policy-agent/opa/rego"
)

func main() {
	fmt.Println("=== OPA with Go Learning Demo ===\n")

	demoBasicEval()
	demoRBAC()
	demoACL()
	demoValidation()
	demoWithJSONData()
	demoComplexQuery()

	fmt.Println("\n=== Demo Complete ===")
}

func demoBasicEval() {
	fmt.Println("1. Basic Policy Evaluation")
	fmt.Println("   Evaluating: allow if input.method == 'GET'")

	ctx := context.Background()

	query, err := rego.New(
		rego.Query("data.basic.allow"),
		rego.Module("basic.rego", `
			package basic
			allow = true { input.method == "GET" }
		`),
	).PrepareForEval(ctx)

	if err != nil {
		log.Fatal(err)
	}

	input := map[string]interface{}{
		"method": "GET",
	}

	rs, err := query.Eval(ctx, rego.EvalInput(input))
	if err != nil {
		log.Fatal(err)
	}

	if len(rs) > 0 {
		fmt.Printf("   Input: method=GET, Result: %v\n", rs[0].Expressions[0].Value)
	} else {
		fmt.Printf("   Input: method=GET, Result: false\n")
	}

	input["method"] = "POST"
	rs, _ = query.Eval(ctx, rego.EvalInput(input))
	if len(rs) > 0 {
		fmt.Printf("   Input: method=POST, Result: %v\n\n", rs[0].Expressions[0].Value)
	} else {
		fmt.Printf("   Input: method=POST, Result: false\n\n")
	}
}

func demoRBAC() {
	fmt.Println("2. RBAC Policy Example")

	ctx := context.Background()

	policy, err := os.ReadFile("policies/rbac.rego")
	if err != nil {
		log.Fatal(err)
	}

	rolesData, err := os.ReadFile("data/roles.json")
	if err != nil {
		log.Fatal(err)
	}

	var data map[string]interface{}
	json.Unmarshal(rolesData, &data)

	r := rego.New(
		rego.Query("data.rbac.allow"),
		rego.Module("rbac.rego", string(policy)),
		rego.Input(map[string]interface{}{
			"user":       "alice",
			"permission": "write",
		}),
		rego.Data(data),
	)

	prepared, err := r.PrepareForEval(ctx)
	if err != nil {
		log.Fatal(err)
	}

	rs, err := prepared.Eval(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("   User 'alice' with permission 'write': %v\n", getResult(rs))

	input := map[string]interface{}{
		"user":       "charlie",
		"permission": "write",
	}
	rs, _ = prepared.Eval(ctx, rego.EvalInput(input))
	fmt.Printf("   User 'charlie' with permission 'write': %v\n\n", getResult(rs))
}

func demoACL() {
	fmt.Println("3. Access Control List Example")

	ctx := context.Background()

	policy, err := os.ReadFile("policies/acl.rego")
	if err != nil {
		log.Fatal(err)
	}

	r := rego.New(
		rego.Query("data.acl.allow"),
		rego.Module("acl.rego", string(policy)),
	)

	prepared, err := r.PrepareForEval(ctx)
	if err != nil {
		log.Fatal(err)
	}

	tests := []map[string]interface{}{
		{"method": "GET", "user": map[string]interface{}{"is_admin": false}},
		{"method": "POST", "user": map[string]interface{}{"is_admin": false}},
		{"method": "POST", "user": map[string]interface{}{"is_admin": true}},
		{"method": "DELETE", "user": map[string]interface{}{"is_admin": true, "department": "IT"}},
		{"method": "DELETE", "user": map[string]interface{}{"is_admin": true, "department": "HR"}},
	}

	for _, input := range tests {
		rs, _ := prepared.Eval(ctx, rego.EvalInput(input))
		user := input["user"].(map[string]interface{})
		fmt.Printf("   Method=%v, Admin=%v, Dept=%v => %v\n",
			input["method"],
			user["is_admin"],
			user["department"],
			getResult(rs))
	}
	fmt.Println()
}

func demoValidation() {
	fmt.Println("4. Input Validation Example")

	ctx := context.Background()

	policy, err := os.ReadFile("policies/validation.rego")
	if err != nil {
		log.Fatal(err)
	}

	r := rego.New(
		rego.Query("data.validation.valid"),
		rego.Module("validation.rego", string(policy)),
	)

	prepared, err := r.PrepareForEval(ctx)
	if err != nil {
		log.Fatal(err)
	}

	testCases := []map[string]interface{}{
		{"username": "john", "email": "john@example.com", "age": 25},
		{"username": "", "email": "john@example.com", "age": 25},
		{"username": "jane", "email": "invalid-email", "age": 30},
		{"username": "bob", "email": "bob@example.com", "age": 15},
	}

	for _, input := range testCases {
		rs, _ := prepared.Eval(ctx, rego.EvalInput(input))
		fmt.Printf("   Username=%v, Email=%v, Age=%v => %v\n",
			input["username"], input["email"], input["age"],
			getResult(rs))
	}
	fmt.Println()
}

func demoWithJSONData() {
	fmt.Println("5. Loading Policy with JSON Data")

	ctx := context.Background()

	policy := `
		package app
		
		default greeting = "Hello"
		
		greeting = msg {
			msg := data.config.greeting
		}
	`

	r := rego.New(
		rego.Query("data.app.greeting"),
		rego.Module("app.rego", policy),
		rego.Data(map[string]interface{}{
			"config": map[string]interface{}{
				"greeting": "Welcome to OPA!",
			},
		}),
	)

	prepared, err := r.PrepareForEval(ctx)
	if err != nil {
		log.Fatal(err)
	}

	rs, err := prepared.Eval(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("   Greeting from data: %v\n\n", getResult(rs))
}

func demoComplexQuery() {
	fmt.Println("6. Complex Query with Multiple Results")

	ctx := context.Background()

	policy := `
		package users
		
		allowed_users[user.name] {
			user := input.users[_]
			user.age >= 18
			user.active == true
		}
	`

	r := rego.New(
		rego.Query("data.users.allowed_users"),
		rego.Module("users.rego", policy),
	)

	prepared, err := r.PrepareForEval(ctx)
	if err != nil {
		log.Fatal(err)
	}

	input := map[string]interface{}{
		"users": []map[string]interface{}{
			{"name": "Alice", "age": 25, "active": true},
			{"name": "Bob", "age": 17, "active": true},
			{"name": "Charlie", "age": 30, "active": false},
			{"name": "Diana", "age": 22, "active": true},
		},
	}

	rs, err := prepared.Eval(ctx, rego.EvalInput(input))
	if err != nil {
		log.Fatal(err)
	}

	if len(rs) > 0 && len(rs[0].Expressions) > 0 {
		results := rs[0].Expressions[0].Value.([]interface{})
		fmt.Printf("   Active users 18+: ")
		for _, u := range results {
			fmt.Printf("%v ", u)
		}
		fmt.Println()
	}
}

func getResult(rs rego.ResultSet) interface{} {
	if len(rs) > 0 && len(rs[0].Expressions) > 0 {
		return rs[0].Expressions[0].Value
	}
	return false
}
