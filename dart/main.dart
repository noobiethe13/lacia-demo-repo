// Simple Dart/Flutter service with an intentional null reference bug.
// This is used for testing Lacia's error detection and fixing capabilities.

class User {
  final String id;
  final String email;
  final String name;
  Profile? profile; // BUG: Often null!

  User({required this.id, required this.email, required this.name, this.profile});
}

class Profile {
  final String bio;
  final String avatarUrl;

  Profile({required this.bio, required this.avatarUrl});
}

class UserService {
  // Simulated database
  final Map<String, User> _users = {
    '1': User(id: '1', email: 'alice@example.com', name: 'Alice'),
    '2': User(id: '2', email: 'bob@example.com', name: 'Bob'),
  };

  // Get user by ID - returns null if not found
  User? getUserById(String userId) {
    return _users[userId];
  }

  // BUG: Doesn't handle null user!
  String getUserEmail(String userId) {
    final user = getUserById(userId);
    
    // This will throw if user is null!
    return user!.email;
  }

  // BUG: Doesn't handle null profile!
  String getUserBio(String userId) {
    final user = getUserById(userId);
    
    if (user == null) {
      return 'Unknown user';
    }
    
    // BUG: profile is null but we access it with !
    return user.profile!.bio;
  }

  // BUG: Force unwrapping nullable list element
  User getFirstActiveUser(List<User?> users) {
    // This will throw if list is empty or first element is null!
    return users.first!;
  }
}

class OrderService {
  // BUG: Doesn't validate input
  double calculateTotal(Map<String, dynamic> orderData) {
    // These will throw if keys don't exist!
    final price = orderData['price'] as double;
    final quantity = orderData['quantity'] as int;
    
    return price * quantity;
  }
}

void main() {
  final userService = UserService();
  
  print('Starting Dart service...');
  
  // This works
  print('User 1 email: ${userService.getUserEmail("1")}');
  
  // This will throw - user doesn't exist
  print('User 999 email: ${userService.getUserEmail("999")}');
  
  // This will also throw - profile is null
  print('User 1 bio: ${userService.getUserBio("1")}');
}
