"use client";

import { useState } from "react";

type AnalysisResult = {
  ticker: string;
  sentiment: string;
  reasoning: string;
};

export default function Home() {
  const [loading, setLoading] = useState(false);
  const [results, setResults] = useState<AnalysisResult[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [symbols, setSymbols] = useState("");

  const runAgent = async () => {
    setLoading(true);
    setError(null);
    try {
      let url = "http://localhost:8080/api/run-agent";
      if (symbols.trim()) {
        url += `?symbols=${encodeURIComponent(symbols.trim())}`;
      }
      const response = await fetch(url);
      if (!response.ok) {
        throw new Error("failed to fetch data.");
      }
      const data = await response.json();
      setResults(data);
    } catch (err: any) {
      setError(err.message || "an error occurred.");
    } finally {
      setLoading(false);
    }
  };

  return (
    <main className="flex flex-col items-start min-h-screen p-8 sm:p-12 font-sans bg-black text-white selection:bg-white selection:text-black">
      <header className="mb-12">
        <h1 className="text-2xl sm:text-3xl font-bold tracking-tight lowercase">market synthesizer.</h1>
        <p className="text-gray-400 mt-2 lowercase">indian stock market agent.</p>
      </header>

      <section className="mb-12 flex flex-col sm:flex-row gap-4 items-start sm:items-center">
        <input
          type="text"
          placeholder="custom symbols (e.g. reliance.ns)"
          value={symbols}
          onChange={(e) => setSymbols(e.target.value)}
          disabled={loading}
          className="px-4 py-2 bg-transparent border border-gray-700 text-white placeholder-gray-500 focus:outline-none focus:border-white transition-colors disabled:opacity-50 lowercase w-full sm:w-80"
        />
        <button
          onClick={runAgent}
          disabled={loading}
          className="px-6 py-2 bg-white text-black font-semibold lowercase transition-colors hover:bg-gray-200 disabled:bg-gray-800 disabled:text-gray-500 cursor-pointer disabled:cursor-not-allowed whitespace-nowrap"
        >
          {loading ? "processing..." : "run agent."}
        </button>
      </section>

      {error && (
        <div className="mb-8 text-red-500 lowercase">
          error: {error}
        </div>
      )}

      {results && (
        <section className="w-full max-w-3xl">
          <h2 className="text-xl font-semibold mb-8 lowercase tracking-tight">results.</h2>
          <div className="flex flex-col gap-8">
            {results.map((item, index) => (
              <div key={index} className="flex flex-col">
                <div className="flex items-baseline gap-3 mb-2">
                  <span className="font-bold text-lg uppercase tracking-wider">{item.ticker}</span>
                  <span
                    className={`lowercase text-sm font-medium ${
                      item.sentiment.toLowerCase() === "bullish"
                        ? "text-green-500"
                        : item.sentiment.toLowerCase() === "bearish"
                        ? "text-red-500"
                        : "text-gray-400"
                    }`}
                  >
                    {item.sentiment}
                  </span>
                </div>
                <p className="text-gray-300 text-base leading-relaxed">
                  {item.reasoning}
                </p>
              </div>
            ))}
          </div>
        </section>
      )}
    </main>
  );
}
