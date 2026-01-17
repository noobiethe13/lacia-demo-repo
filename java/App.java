/**
 * Simple Java application with an intentional NullPointerException bug.
 * This is used for testing Lacia's error detection and fixing capabilities.
 */

package com.example;

import java.util.HashMap;
import java.util.Map;

public class App {
    
    // Simulated database
    private static Map<String, Order> orders = new HashMap<>();
    
    static {
        orders.put("1", new Order("1", "Laptop", 999.99));
        orders.put("2", new Order("2", "Mouse", 29.99));
    }
    
    /**
     * Order class representing a customer order.
     */
    public static class Order {
        private String id;
        private String productName;
        private Double price;
        private Customer customer; // BUG: This is often null!
        
        public Order(String id, String productName, Double price) {
            this.id = id;
            this.productName = productName;
            this.price = price;
            // Note: customer is not set, remains null
        }
        
        public String getId() { return id; }
        public String getProductName() { return productName; }
        public Double getPrice() { return price; }
        public Customer getCustomer() { return customer; }
    }
    
    /**
     * Customer class.
     */
    public static class Customer {
        private String name;
        private String email;
        
        public String getName() { return name; }
        public String getEmail() { return email; }
    }
    
    /**
     * Get order by ID from database.
     * Returns null if order not found.
     */
    public static Order getOrderById(String orderId) {
        return orders.get(orderId);
    }
    
    /**
     * Calculate total for an order including tax.
     * BUG: Doesn't check if order is null!
     */
    public static Double calculateTotal(String orderId) {
        Order order = getOrderById(orderId);
        
        // BUG: order might be null if ID doesn't exist!
        Double price = order.getPrice();
        Double tax = price * 0.1;
        
        return price + tax;
    }
    
    /**
     * Get customer email for an order.
     * BUG: order.getCustomer() returns null!
     */
    public static String getCustomerEmail(String orderId) {
        Order order = getOrderById(orderId);
        
        if (order == null) {
            return "unknown";
        }
        
        // BUG: customer is null, so this throws NullPointerException!
        return order.getCustomer().getEmail();
    }
    
    /**
     * Process an order - combines multiple operations.
     */
    public static void processOrder(String orderId) {
        System.out.println("Processing order: " + orderId);
        
        Double total = calculateTotal(orderId);
        System.out.println("Total: $" + total);
        
        String email = getCustomerEmail(orderId);
        System.out.println("Sending confirmation to: " + email);
    }
    
    public static void main(String[] args) {
        // This will work
        processOrder("1");
        
        // This will throw NullPointerException (order not found)
        processOrder("999");
        
        // This will also throw NullPointerException (customer is null)
        getCustomerEmail("1");
    }
}
