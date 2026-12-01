import { useState } from "react";
import { useEffect } from "react";

type Task = {
  ID: number;
  Title: string;
  Done: boolean;
};

function App() {
  const [message, setMessage] = useState("まだ何もない");
  const [input, setInput] = useState("");
  const [tasks, setTasks] = useState<Task[]>([]);

  async function askGo() {
    const res = await fetch(`http://localhost:8080/add?title=${input}`);
    const text = await res.text();
    setMessage(text);
    getList();
  }

  async function getList() {
    const res = await fetch("http://localhost:8080/list");
    const data = await res.json();
    setTasks(data);
  }

  async function deleteTask(id: number) {
    await fetch(`http://localhost:8080/delete?id=${id}`);
    getList();
  }

  async function toggleDone(id: number) {
    await fetch(`http://localhost:8080/done?id=${id}`);
    getList();
  }

  useEffect(() => {
    getList();
  }, []);

  return (
    <div>
      <h1>My ToDo</h1>
      <p>{message}</p>
      <input value={input} onChange={(e) => setInput(e.target.value)} />
      <button onClick={() => askGo()}>Goに聞く</button>
      <p>タスク数: {tasks.length}件</p>
      <ul>
        {tasks.map((task) => (
          <li key={task.ID}>
            <input
              type="checkbox"
              checked={task.Done}
              onChange={() => toggleDone(task.ID)}
            />
            {task.Title}
            <button onClick={() => deleteTask(task.ID)}>削除</button>
          </li>
        ))}
      </ul>
    </div>
  );
}

export default App;
