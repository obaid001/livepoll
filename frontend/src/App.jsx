
import { useState, useEffect } from "react";
import PollOption from "./PollOption";
import CreatePoll from "./CreatePoll";
import Auth from "./Auth";
import MyPolls from "./MyPolls";

// Restore saved login session
function getSavedSession() {
    try {
        const saved = sessionStorage.getItem("livepoll_session");

        if (!saved) return null;

        const session = JSON.parse(saved);

        return session.user && session.token
            ? session
            : null;
    } catch {
        return null;
    }
}

// Prevent older responses from reducing vote counts
function mergePoll(current, incoming) {

    if (!current || current.id !== incoming.id) {
        return incoming;
    }

    return {
        ...incoming,

        hasVoted: Boolean(
            current.hasVoted || incoming.hasVoted
        ),

        options: incoming.options.map(option => ({
            ...option,

            votes: Math.max(
                option.votes,
                current.options.find(
                    item => item.id === option.id
                )?.votes || 0
            )
        }))
    };
}

function App() {

    const [session, setSession] = useState(getSavedSession);
    const [page, setPage] = useState("dashboard");
    const [poll, setPoll] = useState(null);

    const [pollId, setPollId] = useState(
        new URLSearchParams(window.location.search).get("poll")
    );

    const [error, setError] = useState("");
    const [loading, setLoading] = useState(false);
    const [connected, setConnected] = useState(false);
    const [copyMessage, setCopyMessage] = useState("");
    const [deleted, setDeleted] = useState(false);
    const [voterReady, setVoterReady] = useState(false);
    const [voteMessage, setVoteMessage] = useState("");

    const hasVoted = Boolean(poll?.hasVoted);

    // Calculate total votes
    const totalVotes = poll
        ? poll.options.reduce(
            (total, option) => total + option.votes,
            0
        )
        : 0;

    const shareLink = poll
        ? `${window.location.origin}/?poll=${poll.id}`
        : "";

    // Successful login
    function handleLogin(user, token) {

        const newSession = { user, token };

        setSession(newSession);
        setPage("dashboard");
        setError("");

        try {
            sessionStorage.setItem(
                "livepoll_session",
                JSON.stringify(newSession)
            );
        } catch {
            // Storage may be unavailable
        }
    }

    // Clear authentication
    function clearSession() {

        setSession(null);

        try {
            sessionStorage.removeItem("livepoll_session");
        } catch {
            // Storage may be unavailable
        }
    }

    function handleLogout() {
        clearSession();
        resetPoll();
    }

    function showCreatePoll() {
        setError("");
        setPage("create");
    }

    // Open existing poll
    function openPoll(id) {

        setError("");
        setPoll(null);
        setDeleted(false);
        setConnected(false);
        setCopyMessage("");
        setVoteMessage("");
        setVoterReady(false);
        setPollId(id);

        window.history.replaceState(
            null, "", `?poll=${id}`
        );
    }

    // Return to dashboard
    function resetPoll() {

        setPoll(null);
        setPollId(null);
        setDeleted(false);
        setConnected(false);
        setError("");
        setCopyMessage("");
        setVoteMessage("");
        setVoterReady(false);
        setPage("dashboard");

        window.history.replaceState(
            null, "", window.location.pathname
        );
    }

    // Copy shareable poll link
    async function copyPollLink() {

        try {
            await navigator.clipboard.writeText(shareLink);
            setCopyMessage("Link copied successfully!");
        } catch {
            setCopyMessage("Please copy the link manually.");
        }
    }

    // Load poll and connect to live updates
    useEffect(() => {

        if (!pollId) return;

        let active = true;
        let eventSource;

        function handleDeleted() {

            if (!active) return;

            active = false;

            if (eventSource) {
                eventSource.close();
            }

            setDeleted(true);
            setPoll(null);
            setConnected(false);
            setVoterReady(false);
            setVoteMessage("");
            setCopyMessage("");
            setError("");
        }

        // Fetch latest Redis results
        async function refreshResults() {

            if (!active) return;

            try {

                const response = await fetch(
                    `/api/polls/${pollId}/results`,
                    { cache: "no-store" }
                );

                if (response.status === 404) {
                    handleDeleted();
                    return;
                }

                if (!response.ok) {
                    throw new Error("Failed to fetch results");
                }

                const data = await response.json();

                if (!active) return;

                setPoll(current => {

                    if (!current || current.id !== pollId) {
                        return current;
                    }

                    return {
                        ...current,

                        options: current.options.map(option => ({
                            ...option,

                            votes: Math.max(
                                option.votes,
                                data.votes[String(option.id)]
                                    ?? option.votes
                            )
                        }))
                    };
                });

            } catch (err) {
                console.error("Results update failed:", err);
            }
        }

        // Load poll details
        async function loadPoll() {

            try {

                const response = await fetch(
                    `/api/polls/${pollId}`,
                    {
                        cache: "no-store",
                        credentials: "same-origin"
                    }
                );

                if (response.status === 404) {
                    handleDeleted();
                    return;
                }

                const data = await response.json();

                if (!response.ok) {
                    throw new Error(
                        data.error || "Failed to load poll"
                    );
                }

                if (!active) return;

                setPoll(current => mergePoll(current, data));
                setVoterReady(true);

                eventSource = new EventSource(
                    `/api/polls/${pollId}/stream`
                );

                eventSource.addEventListener("connected", () => {

                    if (!active) return;

                    setConnected(true);
                    refreshResults();
                });

                eventSource.addEventListener(
                    "vote", refreshResults
                );

                eventSource.addEventListener(
                    "heartbeat", refreshResults
                );

                eventSource.addEventListener(
                    "deleted", handleDeleted
                );

                eventSource.onerror = () => {

                    if (!active) return;

                    setConnected(false);
                    refreshResults();
                };

            } catch (err) {

                if (active) {
                    setError(err.message);
                }
            }
        }

        loadPoll();

        return () => {

            active = false;

            if (eventSource) {
                eventSource.close();
            }
        };

    }, [pollId]);

    // Create authenticated poll
    async function createPoll(question, options) {

        setError("");

        if (!session?.token) {
            setError("Please login to create a poll");
            return;
        }

        setLoading(true);

        try {

            const response = await fetch("/api/polls", {

                method: "POST",
                credentials: "same-origin",

                headers: {
                    "Content-Type": "application/json",
                    Authorization: `Bearer ${session.token}`
                },

                body: JSON.stringify({
                    question,
                    options
                })
            });

            const data = await response.json();

            if (response.status === 401) {

                clearSession();

                throw new Error(
                    "Session expired. Please login again."
                );
            }

            if (!response.ok) {
                throw new Error(
                    data.error || "Poll creation failed"
                );
            }

            setDeleted(false);
            setConnected(false);
            setCopyMessage("");
            setVoteMessage("");
            setVoterReady(false);
            setPoll(data);
            setPollId(data.id);

            window.history.replaceState(
                null, "", `?poll=${data.id}`
            );

        } catch (err) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    }

    // Submit vote
    async function vote(optionId) {

        if (
            !poll ||
            deleted ||
            loading ||
            hasVoted ||
            !voterReady
        ) {
            return;
        }

        const votingPollId = poll.id;

        setError("");
        setVoteMessage("");
        setLoading(true);

        try {

            const response = await fetch(
                `/api/polls/${votingPollId}/vote`,
                {
                    method: "POST",
                    credentials: "same-origin",

                    headers: {
                        "Content-Type": "application/json"
                    },

                    body: JSON.stringify({ optionId })
                }
            );

            const data = await response.json();

            if (response.status === 409 && data.hasVoted) {

                setPoll(current => {

                    if (!current || current.id !== votingPollId) {
                        return current;
                    }

                    return {
                        ...current,
                        hasVoted: true
                    };
                });

                setVoteMessage(
                    "You have already voted in this poll."
                );

                return;
            }

            if (response.status === 428) {

                setVoterReady(false);

                throw new Error(
                    "Please enable cookies and refresh the page before voting."
                );
            }

            if (!response.ok) {
                throw new Error(data.error || "Voting failed");
            }

            setPoll(current => {

                if (!current || current.id !== data.id) {
                    return current;
                }

                return mergePoll(current, {
                    ...data,
                    hasVoted: true
                });
            });

            setVoteMessage(
                "Your vote has been submitted successfully!"
            );

        } catch (err) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    }

    return (

        <div className="app-container">

            <h1>Live Polling</h1>

            {session && (

                <div className="user-header">

                    <p>
                        Welcome, <strong>{session.user.name}</strong>
                    </p>

                    <button
                        onClick={resetPoll}
                        disabled={loading}
                    >
                        Dashboard
                    </button>

                    <button
                        onClick={handleLogout}
                        disabled={loading}
                    >
                        Logout
                    </button>

                    <hr />

                </div>
            )}

            {error && !deleted && (
                <p role="alert" style={{ color: "red" }}>
                    {error}
                </p>
            )}

            {loading && !deleted && <p>Loading...</p>}

            {pollId ? (

                deleted ? (

                    <div className="deleted-poll">

                        <h2>Poll Unavailable</h2>

                        <p role="alert" style={{ color: "red" }}>
                            This poll has been deleted
                            or no longer exists.
                        </p>

                        <button onClick={resetPoll}>
                            {session
                                ? "Back to Dashboard"
                                : "Go to Homepage"}
                        </button>

                    </div>

                ) : !poll ? (

                    <div>

                        <p>
                            {error
                                ? "Unable to open poll"
                                : "Opening poll..."}
                        </p>

                        <button onClick={resetPoll}>Back</button>

                    </div>

                ) : (

                    <div className="poll-container">

                        <h2>{poll.question}</h2>

                        <p>Poll ID: {poll.id}</p>

                        <p style={{
                            color: connected ? "green" : "orange"
                        }}>
                            {connected
                                ? "● Live Connected"
                                : "● Connecting..."}
                        </p>

                        {voteMessage && (
                            <p role="status" style={{ color: "green" }}>
                                {voteMessage}
                            </p>
                        )}

                        {hasVoted && !voteMessage && (
                            <p role="status" style={{ color: "green" }}>
                                You have already voted in this poll.
                            </p>
                        )}

                        {!voterReady && !hasVoted && !error && (
                            <p>Preparing voting session...</p>
                        )}

                        <fieldset
                            disabled={loading || hasVoted || !voterReady}
                            style={{ border: "none" }}
                        >

                            {poll.options.map(option => (

                                <PollOption
                                    key={option.id}
                                    name={option.name}
                                    votes={option.votes}
                                    totalVotes={totalVotes}
                                    onVote={() => vote(option.id)}
                                />

                            ))}

                        </fieldset>

                        <h3>Total Votes: {totalVotes}</h3>

                        {hasVoted && (
                            <p>
                                Thank you for participating!
                                Live results will continue updating.
                            </p>
                        )}

                        <hr />

                        <h3>Share this poll</h3>

                        <input
                            type="text"
                            value={shareLink}
                            readOnly
                            aria-label="Poll share link"
                            onClick={e => e.target.select()}
                            style={{
                                width: "100%",
                                padding: "10px"
                            }}
                        />

                        <button onClick={copyPollLink}>
                            Copy Poll Link
                        </button>

                        {copyMessage && (
                            <p role="status">{copyMessage}</p>
                        )}

                        <br />
                        <br />

                        <button
                            onClick={resetPoll}
                            disabled={loading}
                        >
                            {session
                                ? "Back to Dashboard"
                                : "Login to Create a Poll"}
                        </button>

                    </div>
                )

            ) : !session ? (

                <Auth onLogin={handleLogin} />

            ) : page === "create" ? (

                <fieldset
                    disabled={loading}
                    style={{ border: "none" }}
                >

                    <button onClick={resetPoll}>
                        Back to Dashboard
                    </button>

                    <CreatePoll onCreate={createPoll} />

                </fieldset>

            ) : (

                <div className="dashboard-container">

                    <button onClick={showCreatePoll}>
                        + Create New Poll
                    </button>

                    <MyPolls
                        token={session.token}
                        onOpenPoll={openPoll}
                    />

                </div>
            )}

        </div>
    );
}

export default App;
