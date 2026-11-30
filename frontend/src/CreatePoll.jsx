
import { useState } from "react";

function CreatePoll(props) {

    const [question, setQuestion] = useState("");
    const [options, setOptions] = useState(["", ""]);

    function addOption() {
        setOptions([...options, ""]);
    }

    function updateOption(index, value) {
        setOptions(
            options.map((option, i) =>
                i === index ? value : option
            )
        );
    }

    function handleSubmit(e) {
        e.preventDefault();

        if (
            question.trim() === "" ||
            options.some(option => option.trim() === "")
        ) {
            alert("Please fill all fields");
            return;
        }

        props.onCreate(question, options);
    }

    return (
        <form onSubmit={handleSubmit}>

            <h2>Create a Poll</h2>

            <input
                type="text"
                placeholder="Enter your question"
                value={question}
                onChange={e => setQuestion(e.target.value)}
            />

            {options.map((option, index) => (
                <div key={index}>
                    <input
                        type="text"
                        placeholder={`Option ${index + 1}`}
                        value={option}
                        onChange={e =>
                            updateOption(index, e.target.value)
                        }
                    />
                </div>
            ))}

            <button type="button" onClick={addOption}>
                Add Option
            </button>

            <button type="submit">
                Create Poll
            </button>

        </form>
    );
}

export default CreatePoll;
