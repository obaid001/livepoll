
function PollOption({ name, votes, totalVotes, onVote }) {

    const percentage = totalVotes > 0
        ? (votes / totalVotes) * 100
        : 0;

    return (

        <div
            className="poll-option"
            style={{ display: "block" }}
        >

            <div style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                gap: "12px",
                marginBottom: "12px"
            }}>

                <strong>{name}</strong>

                <strong style={{ color: "#4f46e5" }}>
                    {percentage.toFixed(1)}%
                </strong>

            </div>

            {/* Progress bar */}
            <div
                role="progressbar"
                aria-label={`${name} vote percentage`}
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuenow={Number(percentage.toFixed(1))}
                style={{
                    width: "100%",
                    height: "12px",
                    background: "#e2e8f0",
                    borderRadius: "20px",
                    overflow: "hidden"
                }}
            >

                <div style={{
                    width: `${percentage}%`,
                    height: "100%",
                    background: "linear-gradient(90deg, #4f46e5, #818cf8)",
                    borderRadius: "20px",
                    transition: "width 0.5s ease"
                }} />

            </div>

            <div style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                marginTop: "14px"
            }}>

                <p>
                    {votes} {votes === 1 ? "vote" : "votes"}
                </p>

                <button
                    type="button"
                    onClick={onVote}
                    style={{
                        flex: "none",
                        textAlign: "center"
                    }}
                >
                    Vote
                </button>

            </div>

        </div>
    );
}

export default PollOption;
