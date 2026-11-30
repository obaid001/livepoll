
import { useState, useEffect } from "react";

function MyPolls({ token, onOpenPoll }) {

    const [polls, setPolls] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");
    const [deleteError, setDeleteError] = useState("");
    const [message, setMessage] = useState("");
    const [deleting, setDeleting] = useState(null);

    // Fetch logged-in user's polls
    useEffect(() => {

        const controller = new AbortController();

        async function fetchPolls() {

            setLoading(true);
            setError("");
            setPolls([]);

            try {

                const response = await fetch(
                    "/api/polls",
                    {
                        method: "GET",

                        headers: {
                            Authorization: `Bearer ${token}`
                        },

                        cache: "no-store",

                        signal: controller.signal
                    }
                );

                const data = await response.json();

                if (response.status === 401) {

                    throw new Error(
                        "Session expired. Please logout and login again."
                    );
                }

                if (!response.ok) {

                    throw new Error(
                        data.error || "Failed to fetch polls"
                    );
                }

                if (!controller.signal.aborted) {
                    setPolls(data);
                }

            } catch (err) {

                if (!controller.signal.aborted) {
                    setError(err.message);
                }

            } finally {

                if (!controller.signal.aborted) {
                    setLoading(false);
                }
            }
        }

        fetchPolls();

        return () => controller.abort();

    }, [token]);

    // Delete poll
    async function deletePoll(pollId) {

        if (deleting !== null) return;

        const confirmed = window.confirm(
            "Are you sure you want to delete this poll? " +
            "All its votes will be permanently deleted."
        );

        if (!confirmed) return;

        setDeleteError("");
        setMessage("");
        setDeleting(pollId);

        try {

            const response = await fetch(
                `/api/polls/${pollId}`,
                {
                    method: "DELETE",

                    headers: {
                        Authorization: `Bearer ${token}`
                    }
                }
            );

            const data = await response.json();

            if (response.status === 401) {

                throw new Error(
                    "Session expired. Please login again."
                );
            }

            if (!response.ok) {

                throw new Error(
                    data.error || "Failed to delete poll"
                );
            }

            // Remove deleted poll from dashboard
            setPolls(current =>
                current.filter(
                    poll => poll.id !== pollId
                )
            );

            setMessage("Poll deleted successfully!");

        } catch (err) {

            setDeleteError(err.message);

        } finally {

            setDeleting(null);
        }
    }

    // Calculate votes for a single poll
    function getTotalVotes(poll) {

        return poll.options.reduce(
            (total, option) =>
                total + option.votes,
            0
        );
    }

    // Calculate votes across all polls
    const totalVotes = polls.reduce(
        (total, poll) =>
            total + getTotalVotes(poll),
        0
    );

    return (

        <div className="dashboard">

            <h2>My Polls</h2>

            {loading && (
                <p>Loading your polls...</p>
            )}

            {error && (
                <p role="alert" style={{ color: "red" }}>
                    {error}
                </p>
            )}

            {deleteError && (
                <p role="alert" style={{ color: "red" }}>
                    {deleteError}
                </p>
            )}

            {message && (
                <p role="status" style={{ color: "green" }}>
                    {message}
                </p>
            )}

            {!loading && !error && (

                <>

                    <div className="dashboard-stats">

                        <div className="stat-card">

                            <h3>Total Polls</h3>

                            <h2>{polls.length}</h2>

                        </div>

                        <div className="stat-card">

                            <h3>Total Votes</h3>

                            <h2>{totalVotes}</h2>

                        </div>

                    </div>

                    <hr />

                    {polls.length === 0 ? (

                        <p>
                            You haven't created any polls yet.
                        </p>

                    ) : (

                        <div className="poll-list">

                            {polls.map(poll => (

                                <div
                                    className="poll-card"
                                    key={poll.id}
                                >

                                    <h3>{poll.question}</h3>

                                    <p>
                                        Options: {poll.options.length}
                                    </p>

                                    <p>
                                        Total Votes: {
                                            getTotalVotes(poll)
                                        }
                                    </p>

                                    <button
                                        disabled={deleting !== null}
                                        onClick={() =>
                                            onOpenPoll(poll.id)
                                        }
                                    >
                                        Open Poll
                                    </button>

                                    {" "}

                                    <button
                                        className="delete-button"
                                        disabled={deleting !== null}
                                        onClick={() =>
                                            deletePoll(poll.id)
                                        }
                                        style={{
                                            backgroundColor: "#dc2626",
                                            color: "white"
                                        }}
                                    >

                                        {deleting === poll.id
                                            ? "Deleting..."
                                            : "Delete Poll"}

                                    </button>

                                    <hr />

                                </div>

                            ))}

                        </div>

                    )}

                </>

            )}

        </div>
    );
}

export default MyPolls;
