package main

import "testing"

func checkFormatting(t *testing.T, input, want string) {
	t.Helper()
	for _, src := range []string{input, want} {
		got, err := formatGo([]byte(src), "blank")

		if err != nil {
			t.Fatal(err)
		}

		if string(got) != want {
			t.Fatalf("input:\n%s\ngot:\n%s\nwant:\n%s", src, got, want)
		}
	}
}

func TestLeaveCommentsAndRawStringsAlone(t *testing.T) {
	input := "package p\n\nfunc f() {\n\ts := `err := read()\n\nif err != nil {}`\n\terr := read(s)\n\t// Handle failure.\n\tif err != nil {\n\t\treturn\n\t}\n}\n"
	expected := input
	checkFormatting(t, input, expected)
}

func TestSeparateGuardClausesAndFinalReturn(t *testing.T) {
	input := `package admin

func registerUser(ctx context.Context, data signUp, password string) (*models.User, error) {
	if err := viewPanel()(ctx, nil); err != nil {
		return nil, err
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}
	user := &models.User{Name: data.Name, Email: data.Email, Password: hashed}
	return user, model.Create(ctx, user)
}
`
	expected := `package admin

func registerUser(ctx context.Context, data signUp, password string) (*models.User, error) {
	if err := viewPanel()(ctx, nil); err != nil {
		return nil, err
	}

	hashed, err := hash.Make(ctx, password)

	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:     data.Name,
		Email:    data.Email,
		Password: hashed,
	}

	return user, model.Create(ctx, user)
}
`
	checkFormatting(t, input, expected)
}

func TestIndentSwitchCasesAndPreserveRawStrings(t *testing.T) {
	input := "package p\n\nfunc f(x any) {\n\tswitch x.(type) {\n\tcase int:\n\t\tswitch x {\n\t\tcase 1:\n\t\t\tprintln(`first\ncase 2:\nlast`)\n\n\t\tdefault:\n\t\t\treturn\n\t\t}\n\tdefault:\n\t\treturn\n\t}\n}\n"
	expected := "package p\n\nfunc f(x any) {\n\tswitch x.(type) {\n\t\tcase int:\n\t\t\tswitch x {\n\t\t\t\tcase 1:\n\t\t\t\t\tprintln(`first\ncase 2:\nlast`)\n\t\t\t\tdefault:\n\t\t\t\t\treturn\n\t\t\t}\n\t\tdefault:\n\t\t\treturn\n\t}\n}\n"
	checkFormatting(t, input, expected)
}

func TestSeparateCallbacksFromGroupedRoutes(t *testing.T) {
	input := `package routes

func Web(route *routing.Router, cfg *config.Config) {
	list := func(*web.Request) *web.Response { return web.Redirect("/admin/cats") }
	route.Get("/", list)
	route.Get("/cats", list)
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}
`
	expected := `package routes

func Web(route *routing.Router, cfg *config.Config) {
	list := func(*web.Request) *web.Response {
		return web.Redirect("/admin/cats")
	}

	route.Get("/", list)
	route.Get("/cats", list)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
`
	checkFormatting(t, input, expected)
}

func TestExpandSingleEntryMapsInsideCalls(t *testing.T) {
	input := `package routes

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}

var empty = map[string]string{}
`
	expected := `package routes

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"laravel": laravel.Version,
	})
}

var empty = map[string]string{}
`
	checkFormatting(t, input, expected)
}

func TestSeparateInlineErrorCheckFromStructLiteral(t *testing.T) {
	input := `package dogs

func Store(r *web.Request) *web.Response {
	dog := models.Dog{
		Name:  form.Name,
		Breed: form.Breed,
	}
	if err := model.Create(r, &dog); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dogs.create")
}
`
	expected := `package dogs

func Store(r *web.Request) *web.Response {
	dog := models.Dog{
		Name:  form.Name,
		Breed: form.Breed,
	}

	if err := model.Create(r, &dog); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dogs.create")
}
`
	checkFormatting(t, input, expected)
}

func TestExpandSingleFieldStructInsideCall(t *testing.T) {
	input := `package dogs

func Create(r *web.Request) {
	head.Merge(r, head.Head{Title: "Register your dog"})
}
`
	expected := `package dogs

func Create(r *web.Request) {
	head.Merge(r, head.Head{
		Title: "Register your dog",
	})
}
`
	checkFormatting(t, input, expected)
}
