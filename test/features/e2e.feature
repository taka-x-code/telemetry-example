Feature: Full e-commerce lifecycle

  Scenario: Create product, invoice, checkout, and payment
    Given the database schema is migrated
    And the product catalog contains "Laptop" with price 1500

    When I GET "/products"
    Then the response status should be 200
    And the response should contain "Laptop"
    And I save the product ID from the response

    When I POST "/invoice/create" with items "Laptop"
    Then the response status should be 200
    And the response should contain "pending" status
    And I save the "invoice_id" as "lastInvoiceID"

    When I POST "/checkout/item" with product "Laptop" for the saved invoice
    Then the response status should be 200

    When I POST "/payment/make" with gateway "stripe" and amount 1500 for the saved invoice
    Then the response status should be 200
    And the response should contain "pending" status
    And I save the "payment_id" as "lastPaymentID"

    When I GET the payment status for the saved payment
    Then the response status should be 200
    And the response should contain "pending" status