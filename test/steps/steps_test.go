package steps

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"

	"github.com/taka-x-code/telemetry-example/internal/database"
	"github.com/taka-x-code/telemetry-example/internal/server"
)

// featureContext holds the state for a single scenario.
// We use a map to support: And I save the "invoice_id" as "lastInvoiceID"
type featureContext struct {
	db       *sql.DB
	srv      *server.Server
	response *httptest.ResponseRecorder
	storage  map[string]string
}

func newFeatureContext(db *sql.DB) *featureContext {
	repo := database.New(db)
	return &featureContext{
		db:      db,
		srv:     server.New(repo),
		storage: make(map[string]string),
	}
}

// --- Hooks ---

func (c *featureContext) beforeScenario(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
	wd, _ := os.Getwd()
	uri := "file://" + strings.ReplaceAll(wd+"/../../migrations", "\\", "/")

	m, err := migrate.New(uri, "postgres://ecommerce:ecommercepass@localhost:5432/ecommerce_db?sslmode=disable")
	if err != nil {
		return ctx, err
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return ctx, err
	}
	return ctx, nil
}

func (c *featureContext) afterScenario(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
	if c.db != nil {
		_, _ = c.db.Exec("TRUNCATE TABLE payments, invoice_items, invoices, products RESTART IDENTITY CASCADE")
	}
	return ctx, nil
}

// --- Step Definitions ---

func (c *featureContext) theDatabaseSchemaIsMigrated() error {
	return nil // Handled by beforeScenario hook
}

func (c *featureContext) theProductCatalogContains(name string, price int) error {
	var id string
	err := c.db.QueryRow(
		`INSERT INTO products (name, price, stock) VALUES ($1, $2, 10) RETURNING id`,
		name, price,
	).Scan(&id)

	// We save this initially so we can reference it if needed
	if err == nil {
		c.storage["seededProductID"] = id
	}
	return err
}

func (c *featureContext) iGET(path string) error {
	req := httptest.NewRequest("GET", path, nil)
	c.response = httptest.NewRecorder()
	c.srv.HttpServer.Handler.ServeHTTP(c.response, req)
	return nil
}

func (c *featureContext) theResponseStatusShouldBe(code int) error {
	if c.response.Code != code {
		return fmt.Errorf("expected status %d, got %d. Body: %s", code, c.response.Code, c.response.Body.String())
	}
	return nil
}

func (c *featureContext) theResponseShouldContain(text string) error {
	if !strings.Contains(c.response.Body.String(), text) {
		return fmt.Errorf("expected body to contain %q, but got: %s", text, c.response.Body.String())
	}
	return nil
}

func (c *featureContext) iSaveProductIDFromResponse() error {
	// For simplicity, mapping the seeded one. If your GET /products returns the ID,
	// you can parse c.response.Body here instead.
	c.storage["savedProductID"] = c.storage["seededProductID"]
	return nil
}

func (c *featureContext) iSaveTheAs(field, alias string) error {
	var resp map[string]interface{}
	if err := json.Unmarshal(c.response.Body.Bytes(), &resp); err != nil {
		return fmt.Errorf("failed to parse response JSON: %w", err)
	}
	if val, ok := resp[field].(string); ok {
		c.storage[alias] = val
		return nil
	}
	return fmt.Errorf("field %q not found in JSON response", field)
}

// Handles: When I POST "/invoice/create" with items: | Laptop |
func (c *featureContext) iPOSTInvoiceCreateWithItems(item string) error {
	body, _ := json.Marshal(map[string]interface{}{"items": []string{item}})
	return c.performPOST("/invoice/create", body)
}

func (c *featureContext) iPOSTCheckoutItem(path, product string) error {
	body, _ := json.Marshal(map[string]string{
		"product":    product,
		"invoice_id": c.storage["lastInvoiceID"], // Pulled dynamically from storage
	})
	return c.performPOST(path, body)
}

func (c *featureContext) iPOSTPayment(path, gateway string, amount int) error {
	body, _ := json.Marshal(map[string]interface{}{
		"gateway":    gateway,
		"amount":     amount,
		"invoice_id": c.storage["lastInvoiceID"], // Pulled dynamically from storage
	})
	return c.performPOST(path, body)
}

func (c *featureContext) iGETPaymentStatus() error {
	path := fmt.Sprintf("/payment/status?id=%s", c.storage["lastPaymentID"])
	return c.iGET(path)
}

func (c *featureContext) performPOST(path string, body []byte) error {
	req := httptest.NewRequest("POST", path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	c.response = httptest.NewRecorder()
	c.srv.HttpServer.Handler.ServeHTTP(c.response, req)
	return nil
}

// --- Initialization ---

func InitializeScenario(sc *godog.ScenarioContext) {
	// Connect to Postgres
	db, err := sql.Open(
		"postgres",
		"postgres://ecommerce:ecommercepass@localhost:5432/ecommerce_db?sslmode=disable",
	)
	if err != nil {
		panic(fmt.Sprintf("failed to connect to database: %v", err))
	}

	// Create feature context
	ctx := newFeatureContext(db)

	// Hooks
	sc.Before(ctx.beforeScenario)
	sc.After(ctx.afterScenario)

	// Step bindings in Gherkin order
	sc.Step(`^the database schema is migrated$`, ctx.theDatabaseSchemaIsMigrated)
	sc.Step(`^the product catalog contains "([^"]*)" with price (\d+)$`, ctx.theProductCatalogContains)

	sc.Step(`^I GET "([^"]*)"$`, ctx.iGET)
	sc.Step(`^the response status should be (\d+)$`, ctx.theResponseStatusShouldBe)
	sc.Step(`^the response should contain "([^"]*)"$`, ctx.theResponseShouldContain)
	sc.Step(`^I save the product ID from the response$`, ctx.iSaveProductIDFromResponse)

	sc.Step(`^I POST "/invoice/create" with items:$`, ctx.iPOSTInvoiceCreateWithItems)
	sc.Step(`^the response should contain "pending" status$`, ctx.theResponseShouldContain)
	sc.Step(`^I save the "([^"]*)" as "([^"]*)"$`, ctx.iSaveTheAs)

	sc.Step(`^I POST "/checkout/item" with product "([^"]*)" for the saved invoice$`, ctx.iPOSTCheckoutItem)

	sc.Step(`^I POST "/payment/make" with gateway "([^"]*)" and amount (\d+) for the saved invoice$`, ctx.iPOSTPayment)
	sc.Step(`^I save the "([^"]*)" as "([^"]*)"$`, ctx.iSaveTheAs)

	sc.Step(`^I GET the payment status for the saved payment$`, ctx.iGETPaymentStatus)
	sc.Step(`^the response should contain "pending" status$`, ctx.theResponseShouldContain)
}

func TestFeatures(t *testing.T) {
	opts := godog.Options{
		Format:   "pretty",
		Paths:    []string{"../features"},
		TestingT: t,
	}

	st := godog.TestSuite{
		Name:                "bdd",
		ScenarioInitializer: InitializeScenario,
		Options:             &opts,
	}.Run()

	if st != 0 {
		t.Fail()
	}
}
