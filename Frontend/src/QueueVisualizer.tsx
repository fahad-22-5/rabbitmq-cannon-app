import React, { useEffect, useState } from "react";
import "./QueueVisualizer.css";

type BallEvent = {
  type: "enqueued" | "dequeued";
  id: string;
  color?: string;
};

type BallState = "normal" | "exiting";

type Ball = {
  id: string;
  color: string;
  state?: BallState;
};

const QueueVisualizer: React.FC = () => {
  const [queueBalls, setQueueBalls] = useState<Ball[]>([]);
  const [processedBalls, setProcessedBalls] = useState<Ball[]>([]);

  useEffect(() => {
    const ws = new WebSocket("ws://localhost:8080/ws");

    ws.onmessage = (event) => {
        const data: BallEvent = JSON.parse(event.data);

        if (data.type === "enqueued") {
            const initialColor = data.color || "white";
            setQueueBalls((prev) => [
            ...prev,
            { id: data.id, color: initialColor, state: "normal" },
            ]);
        }

        if (data.type === "dequeued") {
            setQueueBalls((prev) =>
            prev.map((b) =>
                b.id === data.id ? { ...b, state: "exiting" } : b
            )
            );

            const color = data.color || "gray";
            setTimeout(() => {
            setQueueBalls((prev) => prev.filter((b) => b.id !== data.id));
            setProcessedBalls((prev) => [
                ...prev,
                { id: data.id, color, state: "normal" },
            ]);
            }, 1200);
        }
    };


    return () => {
      ws.close();
    };
  }, []);

  const fire = async () => {
    await fetch("http://localhost:8080/produce", {
      method: "POST",
    });
  };

  const removeProcessedBall = (id: string) => {
    setProcessedBalls((prev) => prev.filter((b) => b.id !== id));
  };

    const fireWhite = async () => {
        await fetch("http://localhost:8080/produce", {
            method: "POST",
        });
    };

    const fireGray = async () => {
        await fetch("http://localhost:8080/produce-gray", {
            method: "POST",
        });
    };


  return (
    <div className="qv-root">
      <div className="qv-main">
  {/* LEFT: two cannons (white + gray) */}
  <div className="qv-cannons-column">
    {/* Top cannon (white) */}
    <div className="qv-cannon-wrapper">
      <div className="qv-cannon-shadow" />
      <div className="qv-cannon" onClick={fireWhite}>
        <div className="qv-cannon-mouth" />
        <div className="qv-cannon-base qv-cannon-base-left" />
        <div className="qv-cannon-base qv-cannon-base-right" />
      </div>
    </div>

    {/* Bottom cannon (gray) */}
    <div className="qv-cannon-wrapper">
      <div className="qv-cannon-shadow" />
      <div className="qv-cannon qv-cannon-gray" onClick={fireGray}>
        <div className="qv-cannon-mouth" />
        <div className="qv-cannon-base qv-cannon-base-left" />
        <div className="qv-cannon-base qv-cannon-base-right" />
      </div>
    </div>
  </div>

  {/* Middle and right sections stay the same */}
  <div className="qv-queue-wrapper">
    <div className="qv-queue-rails">
      <div className="qv-rail qv-rail-top" />
      <div className="qv-rail qv-rail-bottom" />
      <div className="qv-queue-balls">
        {queueBalls.map((ball, index) => (
          <div
            key={ball.id}
            className={
              "qv-ball qv-ball-queue" +
              (ball.state === "exiting" ? " qv-ball-queue-exiting" : "")
            }
            style={{
              backgroundColor: ball.color,
              right: `${30 + index * 55}px`,
            }}
          />
        ))}
      </div>
    </div>
  </div>

  <div className="qv-processed-wrapper">
    <div className="qv-trash">
      {processedBalls.map((ball) => (
        <div
          key={ball.id}
          className="qv-ball qv-ball-processed"
          style={{ backgroundColor: ball.color }}
          onClick={() => removeProcessedBall(ball.id)}
        />
      ))}
    </div>
  </div>
</div>

    </div>
  );
};

export default QueueVisualizer;
