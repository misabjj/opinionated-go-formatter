package cli

import (
	"strings"
	"testing"
)

func checkFormatting(test *testing.T, input, want string) {
	test.Helper()

	for _, src := range []string{input, want} {
		options := formatOptions{
			maxWidth: defaultMaxWidth,
		}

		got, err := options.formatGo([]byte(src), "blank")

		if err != nil {
			test.Fatal(err)
		}

		if string(got) != want {
			test.Fatalf("input:\n%s\ngot:\n%s\nwant:\n%s", src, got, want)
		}
	}
}

func TestExpandAdjacentMethods(test *testing.T) {
	input := `func (*Inspire) Name() string        { return "inspire" }
func (*Inspire) Description() string { return "Display an inspiring quote" }
`
	expected := `func (*Inspire) Name() string {
	return "inspire"
}

func (*Inspire) Description() string {
	return "Display an inspiring quote"
}
`
	checkFormatting(test, input, expected)
	checkFormatting(
		test,
		"package commands\n\n"+input,
		"package commands\n\n"+expected,
	)
}

func TestExpandFunctionsWithDocumentation(test *testing.T) {
	input := `package example

func original() int { return 1 }
// Next returns the next number.
func Next() int { return original() + 1 }

func empty() {}

func external()
`
	expected := `package example

func original() int {
	return 1
}

// Next returns the next number.
func Next() int {
	return original() + 1
}

func empty() {}

func external()
`
	checkFormatting(test, input, expected)
}

func TestLeaveCommentsAndRawStringsAlone(test *testing.T) {
	input := "package example\n\nfunc process() {\n\tmessage := `err := " +
		"read()\n\nif err != nil {}`\n\terr := read(message)\n\t// Handle " +
		"failure.\n\tif err != nil {\n\t\treturn\n\t}\n}\n"
	expected := input
	checkFormatting(test, input, expected)
}

func TestSeparateGuardClausesAndFinalReturn(test *testing.T) {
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

func registerUser(
	ctx context.Context,
	data signUp,
	password string,
) (*models.User, error) {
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
	checkFormatting(test, input, expected)
}

func TestIndentSwitchCasesAndPreserveRawStrings(test *testing.T) {
	input := "package example\n\nfunc classify(value any) {\n\tswitch " +
		"value.(type) {\n\tcase int:\n\t\tswitch value {\n\t\tcase " +
		"1:\n\t\t\tprintln(`first\ncase " +
		"2:\nlast`)\n\n\t\tdefault:\n\t\t\treturn\n\t\t}\n\tdefault:\n\t\treturn\n\t}\n}\n"
	expected := "package example\n\nfunc classify(value any) {\n\tswitch " +
		"value.(type) {\n\t\tcase int:\n\t\t\tswitch value {\n\t\t\t\tcase " +
		"1:\n\t\t\t\t\tprintln(`first\ncase " +
		"2:\nlast`)\n\n\t\t\t\tdefault:\n\t\t\t\t\treturn\n\t\t\t}\n\n\t\tdefault:\n\t\t\treturn\n\t}\n}\n"
	checkFormatting(test, input, expected)
}

func TestSeparateCallbacksFromGroupedRoutes(test *testing.T) {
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
	checkFormatting(test, input, expected)
}

func TestExpandFieldsWithOmittedElementType(test *testing.T) {
	input := `package seeders

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}
`
	expected := `package seeders

var All = []laravel.Seeder{
	{
		Name:          "database",
		Run:           database,
		WithoutEvents: true,
	},
}
`
	checkFormatting(test, input, expected)
}

func TestKeepUnkeyedAndEmptyElementsCompact(test *testing.T) {
	source := `package example

var points = []Point{{1, 2}, {}}
var scores = [][]int{{3: 7}}
`
	checkFormatting(test, source, source)
}

func TestExpandSingleEntryMapsInsideCalls(test *testing.T) {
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
	checkFormatting(test, input, expected)
}

func TestExpandStringKeysInNamedMaps(test *testing.T) {
	input := `package example

func checkCats() {
	client.AssertDatabaseHas("cats", db.Values{"name": "Miso", "breed": "Siamese"})
	save(Values{"breed": nil})
}

var empty = db.Values{}
var indexed = Scores{3: 7}
`
	expected := `package example

func checkCats() {
	client.AssertDatabaseHas("cats", db.Values{
		"name":  "Miso",
		"breed": "Siamese",
	})
	save(Values{
		"breed": nil,
	})
}

var empty = db.Values{}
var indexed = Scores{3: 7}
`
	checkFormatting(test, input, expected)
}

func TestSplitChainedCallsAroundMultilineArguments(test *testing.T) {
	input := `package example

func checkCats() {
	user := client.Create(factories.User)
	halogentest.ResourceAt("/admin/cats").Store(test, client.ActingAs(&user).Client, map[string]any{
		"name":  "  ",
		"breed": strings.Repeat("x", 81),
	}).AssertInvalid("name", "breed")
	client.AssertDatabaseEmpty("cats")
	client.Get("/admin/cats").AssertOK()
}
`
	expected := `package example

func checkCats() {
	user := client.Create(factories.User)

	halogentest.
		ResourceAt("/admin/cats").
		Store(test, client.ActingAs(&user).Client, map[string]any{
			"name":  "  ",
			"breed": strings.Repeat("x", 81),
		}).
		AssertInvalid("name", "breed")

	client.AssertDatabaseEmpty("cats")
	client.Get("/admin/cats").AssertOK()
}
`
	checkFormatting(test, input, expected)
}

func TestAdjacentChainsShareOneBlankLine(test *testing.T) {
	input := "user := " +
		"create()\nclient.As(user).Get(path).AssertOK()\nrecords := " +
		"store.Query().Filter(active).All()\ncheck(records)\n"
	expected := `user := create()

client.
	As(user).
	Get(path).
	AssertOK()

records := store.
	Query().
	Filter(active).
	All()

check(records)
`
	checkFormatting(test, input, expected)
}

func TestSplitLongChainOnceAndKeepComments(test *testing.T) {
	input := `package example

func find() {
	result := store.Query[Cat](). // keep this comment
		Filter("active").Sort("name").All()
}
`
	expected := `package example

func find() {
	result := store.
		Query[Cat](). // keep this comment
		Filter("active").
		Sort("name").
		All()
}
`
	checkFormatting(test, input, expected)
}

func TestSeparateInlineErrorCheckFromStructLiteral(test *testing.T) {
	input := `package dogs

func Store(request *web.Request) *web.Response {
	dog := models.Dog{
		Name:  form.Name,
		Breed: form.Breed,
	}
	if err := model.Create(request, &dog); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dogs.create")
}
`
	expected := `package dogs

func Store(request *web.Request) *web.Response {
	dog := models.Dog{
		Name:  form.Name,
		Breed: form.Breed,
	}

	if err := model.Create(request, &dog); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dogs.create")
}
`
	checkFormatting(test, input, expected)
}

func TestExpandSingleFieldStructInsideCall(test *testing.T) {
	input := `package dogs

func Create(request *web.Request) {
	head.Merge(request, head.Head{Title: "Register your dog"})
}
`
	expected := `package dogs

func Create(request *web.Request) {
	head.Merge(request, head.Head{
		Title: "Register your dog",
	})
}
`
	checkFormatting(test, input, expected)
}

func TestRemoveBlankLinesBetweenArguments(test *testing.T) {
	expected := `return validation.For(form,
	rule.Field(&form.Prize, rule.Required, rule.Max(100)),
	rule.Field(&form.Capacity, rule.Required, rule.Between(2, 100)),
)
`
	input := strings.ReplaceAll(expected, ",\n\t", ",\n\n\t")
	checkFormatting(test, input, expected)
}

func TestPreserveSpacingInsideArgumentsAndAroundComments(test *testing.T) {
	source := `run(first,

	// Keep the handler with its documentation.
	func() {
		start()

		return
	},
	"last",
)
`
	checkFormatting(test, source, source)
}

func TestRemoveLeadingBlankLineInMethod(test *testing.T) {
	input := `package dogs

func (form *NewDog) Rules() validation.Rules {

	return validation.For(form,
		rule.Field(&form.Name, rule.Required, rule.Max(80)),
		rule.Field(&form.Breed, rule.Max(80)),
	)
}
`
	expected := `package dogs

func (form *NewDog) Rules() validation.Rules {
	return validation.For(form,
		rule.Field(&form.Name, rule.Required, rule.Max(80)),
		rule.Field(&form.Breed, rule.Max(80)),
	)
}
`
	checkFormatting(test, input, expected)
}

func TestFunctionOpeningKeepsCommentSpacing(test *testing.T) {
	input := `package dogs

func handler() {

	// Only register dogs with a name.

	register(func() {

		save()
	})
}
`
	expected := `package dogs

func handler() {
	// Only register dogs with a name.

	register(func() {
		save()
	})
}
`
	checkFormatting(test, input, expected)
}

func TestRemoveBlankLineInsideErrorGuard(test *testing.T) {
	input := `package dogs

func store(request *web.Request) *web.Response {
	dog := newDog()
	if err := model.Create(request, &dog); err != nil {

		return web.Fail(err)
	}
	return web.RedirectRoute("dogs.create")
}
`
	expected := `package dogs

func store(request *web.Request) *web.Response {
	dog := newDog()

	if err := model.Create(request, &dog); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dogs.create")
}
`
	checkFormatting(test, input, expected)
}

func TestBlankLinesInNestedBlocks(test *testing.T) {
	input := `package dogs

func register() {
	if ready() {

		for _, dog := range dogs {

			check(dog)

			save(dog)
		}
	} else {

		retry()
	}
}
`
	expected := `package dogs

func register() {
	if ready() {
		for _, dog := range dogs {
			check(dog)

			save(dog)
		}
	} else {
		retry()
	}
}
`
	checkFormatting(test, input, expected)
}

func TestRemoveBlankLineBeforeClosingBrace(test *testing.T) {
	input := `package dogs

func store(request *web.Request) *web.Response {
	if err := model.Create(request, &dog); err != nil {
		return web.Fail(err)

	}

	inertia.Flash(request, "registeredDog", dog.Name)

	return web.RedirectRoute("dogs.create")

}
`
	expected := `package dogs

func store(request *web.Request) *web.Response {
	if err := model.Create(request, &dog); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(request, "registeredDog", dog.Name)

	return web.RedirectRoute("dogs.create")
}
`
	checkFormatting(test, input, expected)
}

func TestClosingBracePreservesSnippetNewline(test *testing.T) {
	input := "if ready() {\n\tsave()\n\n}\n"
	expected := "if ready() {\n\tsave()\n}\n"
	checkFormatting(test, input, expected)
}

func TestCompactSwitchClauses(test *testing.T) {
	input := `package admin

func checkAccess() error {
	switch environment {
	case local,
		testing:

		return nil
	default:

		return auth.Deny(
			"The admin panel admits nobody outside local development " +
				"and tests until the application sets its access " +
				"rule.",
		)
	}
}
`
	expected := `package admin

func checkAccess() error {
	switch environment {
		case local,
			testing:
			return nil

		default:
			return auth.Deny(
				"The admin panel admits nobody outside local development " +
					"and tests until the application sets its access " +
					"rule.",
			)
	}
}
`
	checkFormatting(test, input, expected)
}

func TestCompactSelectClauses(test *testing.T) {
	input := `package example

func listen() {
	select {
	case message := <-messages:

		// Record the message before processing.
		record(message)

		process(message)
	default:

		return
	}
}
`
	expected := `package example

func listen() {
	select {
	case message := <-messages:
		// Record the message before processing.
		record(message)

		process(message)

	default:
		return
	}
}
`
	checkFormatting(test, input, expected)
}

func TestCompactPolicyLiteralOpening(test *testing.T) {
	expected := `package admin

func cats() *Resource[models.Cat] {
	return panels.
		NewResource[models.Cat]().
		Policy(Policy[models.Cat]{
			GuestViewAny: func() auth.GuestAbility[models.User] {
				return func(context.Context, *models.User) error {
					return nil
				}
			},
			ViewAny: viewPanel,
			Create:  viewPanel,
			Update:  deny,
			Delete:  deny,
		}).
		WithoutEditPage()
}
`
	opening := "Policy(Policy[models.Cat]{\n"
	input := strings.Replace(expected, opening, opening+"\n", 1)
	checkFormatting(test, input, expected)
}

func TestPreserveBlankLinesBetweenLiteralGroups(test *testing.T) {
	input := `package example

var names = []string{

	// Domestic
	"Miso",

	// Wild
	"Lynx",
}

var empty = Policy{}

var next = true
`
	expected := strings.Replace(input, "[]string{\n\n", "[]string{\n", 1)
	checkFormatting(test, input, expected)
}

func TestBlankLineBeforeSwitch(test *testing.T) {
	input := `package example

func inspect(stmt ast.Stmt) {
	var values []ast.Expr
	switch statement := stmt.(type) {
		case *ast.AssignStmt:
			values = statement.Rhs
	}
	for _, value := range values {
		kind := classify(value)
		switch kind {
			case literal:
				record(value)
		}
	}
}
`
	expected := `package example

func inspect(stmt ast.Stmt) {
	var values []ast.Expr

	switch statement := stmt.(type) {
		case *ast.AssignStmt:
			values = statement.Rhs
	}

	for _, value := range values {
		kind := classify(value)

		switch kind {
			case literal:
				record(value)
		}
	}
}
`
	checkFormatting(test, input, expected)
}

func TestSeparateConditionsLoopsAndCases(test *testing.T) {
	input := `package example

func process(values []string) {
	count := len(values)
	if count == 0 {
		return
	} else if count == 1 {
		notify()
	}
	first := values[0]
	for index := 1; index < count; index++ {
		check(values[index])
	}
	for _, value := range values {
		switch value {
		case first:
			save(value)
		case "":
			continue
		default:
			log(value)
			if ready() {
				send(value)
			}
		}
	}
}
`
	expected := `package example

func process(values []string) {
	count := len(values)

	if count == 0 {
		return
	} else if count == 1 {
		notify()
	}

	first := values[0]

	for index := 1; index < count; index++ {
		check(values[index])
	}

	for _, value := range values {
		switch value {
			case first:
				save(value)

			case "":
				continue

			default:
				log(value)

				if ready() {
					send(value)
				}
		}
	}
}
`
	checkFormatting(test, input, expected)
}

func TestSeparateShortAssignmentCases(test *testing.T) {
	input := `package example

func inspect(node ast.Node) {
	switch node := node.(type) {
	case *ast.SwitchStmt:
		body = node.Body
	case *ast.TypeSwitchStmt:
		body = node.Body
	default:
		body = nil
	}
}
`
	expected := `package example

func inspect(node ast.Node) {
	switch node := node.(type) {
		case *ast.SwitchStmt:
			body = node.Body

		case *ast.TypeSwitchStmt:
			body = node.Body

		default:
			body = nil
	}
}
`
	checkFormatting(test, input, expected)
}

func TestSeparateLongAssignmentCases(test *testing.T) {
	expected := `package example

func choose(kind string) {
	switch kind {
		case "first":
			value = first

		case "second":
			value = build(
				second,
			)

		case "third":
			value = third
			save(value)

		case "last":
			value = last
	}
}
`
	checkFormatting(
		test,
		strings.ReplaceAll(expected, "\n\n\t\tcase", "\n\t\tcase"),
		expected,
	)
}

func TestSeparateStatementBlocksFromNeighbors(test *testing.T) {
	blocks := []string{
		"if ready() {\n\tsend()\n}",
		"if ready() {\n\tsend()\n} else {\n\tretry()\n}",
		"for running() {\n\tstep()\n}",
		"for _, item := range items {\n\tsave(item)\n}",
		"switch kind {\n\tcase active:\n\t\tsend()\n}",
		"switch value.(type) {\n\tcase int:\n\t\tcount()\n}",
		"select {\ncase <-done:\n\tstop()\n}",
		"{\n\twork()\n}",
	}

	for _, block := range blocks {
		input := "prepare()\n" + block + "\nfinish()\n"
		expected := "prepare()\n\n" + block + "\n\nfinish()\n"
		checkFormatting(test, input, expected)
	}
}

func TestSeparateMultilineLiteralFromNextAssignment(test *testing.T) {
	expected := `package tickets

func claim() {
	prepare()
	ticket := models.Ticket{
		RaffleID: raffle.ID,
		UserID:   models.CurrentUser(request).ID,
		Number:   form.Number,
	}

	err = actions.ClaimTicket(request, &ticket)
}
`
	input := strings.Replace(expected, "}\n\n\terr =", "}\n\terr =", 1)
	checkFormatting(test, input, expected)
}

func TestSeparateExpandedPointerLiteralFromCall(test *testing.T) {
	input := "dog := &Dog{Name: \"Miso\"}\nsave(dog)\n"
	expected := "dog := &Dog{\n\tName: \"Miso\",\n}\n\nsave(dog)\n"
	checkFormatting(test, input, expected)
}

func TestBlockSpacingIgnoresInlineLiteralBraces(test *testing.T) {
	source := `package example

func register() {
	dog := Dog{}
	save(dog)
	println("}")
	finish()
}
`
	checkFormatting(test, source, source)
}

func TestKeepFirstLoopNextToClauseLabel(test *testing.T) {
	expected := `package example

func inspect(node ast.Node) {
	switch node := node.(type) {
		case *ast.Ident,
			*ast.SelectorExpr,
			*ast.IndexExpr,
			*ast.IndexListExpr,
			*ast.StructType:
			for _, element := range elements {
				check(element)
			}

		case *ast.BlockStmt:
			for _, statement := range node.List {
				inspect(statement)
			}

		default:
			return
	}

	select {
	case <-ready:
		for active() {
			step()
		}

	default:
		for waiting() {
			wait()
		}
	}
}
`
	input := strings.ReplaceAll(expected, ":\n", ":\n\n")
	checkFormatting(test, input, expected)
}
