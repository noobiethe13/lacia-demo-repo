/**
 * Simple Express application with an intentional null reference bug.
 * This is used for testing Lacia's error detection and fixing capabilities.
 */

const express = require('express');
const app = express();

app.use(express.json());

/**
 * Process user data.
 * BUG: No null check for user object!
 */
function processUser(user) {
    // This will throw TypeError if user is undefined
    const email = user.email;
    const name = user.name;
    
    return {
        email: email.toLowerCase(),
        displayName: name.toUpperCase()
    };
}

/**
 * Get user profile from database (simulated).
 * Sometimes returns null to simulate missing data.
 */
function getUserFromDatabase(userId) {
    // Simulate database lookup - sometimes returns null
    if (userId === 'missing') {
        return null;
    }
    return {
        id: userId,
        email: 'user@example.com',
        name: 'Demo User'
    };
}

// Health check
app.get('/api/health', (req, res) => {
    res.json({ status: 'healthy' });
});

// Get user endpoint - has the bug
app.get('/api/users/:id', (req, res) => {
    const userId = req.params.id;
    
    // BUG: getUserFromDatabase can return null, but we don't check!
    const user = getUserFromDatabase(userId);
    
    if (!user) {
        return res.status(404).json({ error: 'User not found' });
    }

    const processed = processUser(user);
    
    res.json(processed);
});

// Create user endpoint
app.post('/api/users', (req, res) => {
    const userData = req.body;
    
    // BUG: req.body might not have expected properties
    if (!userData || !userData.email || !userData.name) {
        return res.status(400).json({ error: 'User email and name are required' });
    }

    const processed = processUser(userData);
    
    res.json({
        message: 'User created',
        user: processed
    });
});

// List users
app.get('/api/users', (req, res) => {
    const users = [
        { id: '1', email: 'alice@example.com', name: 'Alice' },
        { id: '2', email: 'bob@example.com', name: 'Bob' }
    ];
    
    res.json(users);
});

const PORT = process.env.PORT || 3001;
app.listen(PORT, () => {
    console.log(`Server running on port ${PORT}`);
});

module.exports = app;
