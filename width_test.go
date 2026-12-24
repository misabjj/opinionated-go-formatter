package main

import (
	"strings"
	"testing"
)

func TestWidthBoundary(test *testing.T) {
	argument := strings.Repeat("á", 66)
	input := "package example\n\nfunc send() {\n\tstore(" + argument +
		", 1)\n}\n"
	checkFormatting(test, input, input)

	longer := argument + "á"
	expected := "package example\n\nfunc send() {\n\tstore(\n\t\t" + longer +
		",\n\t\t1,\n\t)\n}\n"
	checkFormatting(test, strings.Replace(input, argument, longer, 1), expected)
}

func TestWidthWrapsShortChainWhenNeeded(test *testing.T) {
	input := `package example

func checkCats() {
	client := setup()
	halogentest.ReadList(test, client.Get("/admin/cats")).AssertCountTableRecords(2)
	done()
}
`
	expected := `package example

func checkCats() {
	client := setup()

	halogentest.
		ReadList(test, client.Get("/admin/cats")).
		AssertCountTableRecords(2)

	done()
}
`
	checkFormatting(test, input, expected)
}

func TestWidthPreservesCommentsAndRawStrings(test *testing.T) {
	longText := strings.Repeat("long text ", 10) + "end"
	source := "package example\n\n// " + longText + "\nvar message = `" +
		longText +
		"`\n"
	checkFormatting(test, source, source)
}

func TestWidthInSnippet(test *testing.T) {
	input := "publish(currentAccount, selectedChannel, " +
		"formattedNotification, subscriberOptions...)\n"
	expected := "publish(\n\tcurrentAccount,\n\tselectedChannel,\n\tformattedNotification,\n\tsubscriberOptions...,\n)\n"
	checkFormatting(test, input, expected)
}

func TestWidthWrapsBinaryCondition(test *testing.T) {
	input := `package example

func send() {
	if account.HasVerifiedEmailAddress() && subscription.AcceptsNewslettersAndOffers() {
		notify()
	}
}
`
	expected := `package example

func send() {
	if account.HasVerifiedEmailAddress() &&
		subscription.AcceptsNewslettersAndOffers() {
		notify()
	}
}
`
	checkFormatting(test, input, expected)
}

func TestWidthWrapsStringArgument(test *testing.T) {
	input := `package example

func check() {
	return auth.Deny("The admin panel admits nobody outside local development and tests until the application sets its access rule.")
}
`
	expected := `package example

func check() {
	return auth.Deny(
		"The admin panel admits nobody outside local development and tests " +
			"until the application sets its access rule.",
	)
}
`
	checkFormatting(test, input, expected)
}

func TestWidthWrapsCases(test *testing.T) {
	input := `package example

func render() {
	switch kind {
	case defaultSubscription, monthlySubscription, annualSubscription, specialSubscription:
		show()
	}
}
`
	expected := `package example

func render() {
	switch kind {
		case defaultSubscription,
			monthlySubscription,
			annualSubscription,
			specialSubscription:
			show()
	}
}
`
	checkFormatting(test, input, expected)
}

func TestWidthWrapsAssignment(test *testing.T) {
	input := `package example

func run() {
	selectedSubscriberNotificationSettings := currentSubscriber.DefaultNotificationSettings
}
`
	expected := `package example

func run() {
	selectedSubscriberNotificationSettings :=
		currentSubscriber.DefaultNotificationSettings
}
`
	checkFormatting(test, input, expected)
}
