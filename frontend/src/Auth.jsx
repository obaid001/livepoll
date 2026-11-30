
import { useState } from "react";

function Auth({ onLogin }) {

    const [mode, setMode] = useState("login");
    const [name, setName] = useState("");
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");

    const [error, setError] = useState("");
    const [message, setMessage] = useState("");
    const [loading, setLoading] = useState(false);

    // Switch between login and signup
    function switchMode() {

        setMode(current =>
            current === "login" ? "signup" : "login"
        );

        setError("");
        setMessage("");
        setPassword("");
    }

    // Handle form submission
    async function handleSubmit(e) {

        e.preventDefault();

        setError("");
        setMessage("");
        setLoading(true);

        try {

            const isSignup = mode === "signup";

            const endpoint = isSignup
                ? "/api/auth/signup"
                : "/api/auth/login";

            const body = isSignup
                ? { name, email, password }
                : { email, password };

            const response = await fetch(endpoint, {

                method: "POST",

                headers: {
                    "Content-Type": "application/json"
                },

                body: JSON.stringify(body)
            });

            const data = await response.json();

            if (!response.ok) {
                throw new Error(
                    data.error || "Authentication failed"
                );
            }

            // Signup successful
            if (isSignup) {

                setMode("login");
                setPassword("");

                setMessage(
                    "Account created successfully! Please login."
                );

            } else {

                // Login successful
                onLogin(data.user, data.token);
            }

        } catch (err) {

            setError(err.message);

        } finally {

            setLoading(false);
        }
    }

    return (

        <div className="auth-container">

            <h2>
                {mode === "login"
                    ? "Login"
                    : "Create Account"}
            </h2>

            {error && (
                <p role="alert" style={{ color: "red" }}>
                    {error}
                </p>
            )}

            {message && (
                <p role="status" style={{ color: "green" }}>
                    {message}
                </p>
            )}

            <form onSubmit={handleSubmit}>

                <fieldset
                    disabled={loading}
                    style={{ border: "none" }}
                >

                    {mode === "signup" && (

                        <div>

                            <label htmlFor="auth-name">
                                Full Name
                            </label>

                            <br />

                            <input
                                id="auth-name"
                                type="text"
                                placeholder="Enter your name"
                                value={name}
                                onChange={e =>
                                    setName(e.target.value)
                                }
                                autoComplete="name"
                                maxLength={100}
                                required
                            />

                        </div>
                    )}

                    <br />

                    <div>

                        <label htmlFor="auth-email">
                            Email Address
                        </label>

                        <br />

                        <input
                            id="auth-email"
                            type="email"
                            placeholder="Enter your email"
                            value={email}
                            onChange={e =>
                                setEmail(e.target.value)
                            }
                            autoComplete="email"
                            maxLength={254}
                            required
                        />

                    </div>

                    <br />

                    <div>

                        <label htmlFor="auth-password">
                            Password
                        </label>

                        <br />

                        <input
                            id="auth-password"
                            type="password"
                            placeholder="Enter your password"
                            value={password}
                            onChange={e =>
                                setPassword(e.target.value)
                            }
                            autoComplete={
                                mode === "signup"
                                    ? "new-password"
                                    : "current-password"
                            }
                            minLength={
                                mode === "signup" ? 12 : 1
                            }
                            maxLength={72}
                            required
                        />

                    </div>

                    {mode === "signup" && (
                        <p>
                            Use at least 12 characters.
                        </p>
                    )}

                    <br />

                    <button type="submit">

                        {loading
                            ? "Please wait..."
                            : mode === "login"
                                ? "Login"
                                : "Sign Up"}

                    </button>

                </fieldset>

            </form>

            <p>
                {mode === "login"
                    ? "Don't have an account?"
                    : "Already have an account?"}
            </p>

            <button
                type="button"
                onClick={switchMode}
                disabled={loading}
            >

                {mode === "login"
                    ? "Create Account"
                    : "Login"}

            </button>

        </div>
    );
}

export default Auth;
