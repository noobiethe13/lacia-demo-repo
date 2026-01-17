// Simple Rust HTTP server with an intentional unwrap panic bug.
// This is used for testing Lacia's error detection and fixing capabilities.

use std::collections::HashMap;

// User struct
#[derive(Debug, Clone)]
struct User {
    id: String,
    email: String,
    name: String,
}

// Simulated database
fn get_user_from_db(user_id: &str) -> Option<User> {
    let mut users: HashMap<&str, User> = HashMap::new();
    users.insert("1", User {
        id: "1".to_string(),
        email: "alice@example.com".to_string(),
        name: "Alice".to_string(),
    });
    users.insert("2", User {
        id: "2".to_string(),
        email: "bob@example.com".to_string(),
        name: "Bob".to_string(),
    });
    
    users.get(user_id).cloned()
}

// BUG: Uses unwrap() on Option without checking!
fn get_user_email(user_id: &str) -> String {
    let user = get_user_from_db(user_id);
    
    // This will panic if user is None!
    user.unwrap().email
}

// BUG: Doesn't handle Result errors properly
fn parse_config(config_str: &str) -> i32 {
    // This will panic on invalid input!
    config_str.parse::<i32>().unwrap()
}

// BUG: Index out of bounds risk
fn get_first_item(items: Vec<String>) -> String {
    // This will panic on empty vector!
    items[0].clone()
}

fn handle_request(path: &str, user_id: &str) -> String {
    match path {
        "/api/health" => "OK".to_string(),
        "/api/user" => {
            let email = get_user_email(user_id);
            format!("User email: {}", email)
        },
        "/api/config" => {
            let value = parse_config("not_a_number");
            format!("Config value: {}", value)
        },
        _ => "Not Found".to_string(),
    }
}

fn main() {
    println!("Starting Rust server...");
    
    // This will panic - user "999" doesn't exist
    let result = handle_request("/api/user", "999");
    println!("{}", result);
}

#[cfg(test)]
mod tests {
    use super::*;
    
    #[test]
    fn test_existing_user() {
        let email = get_user_email("1");
        assert_eq!(email, "alice@example.com");
    }
    
    #[test]
    #[should_panic]
    fn test_missing_user() {
        // This should panic
        get_user_email("999");
    }
}
