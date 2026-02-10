import sys
import json

def main():
    # If a query argument is provided, use it; otherwise default to empty string
    query = sys.argv[1] if len(sys.argv) > 1 else ""

    # Trivial logic: accept if query is not empty
    result = {
        "input": query,
        "accepted": len(query) > 0,
        "message": "query received" if len(query) > 0 else "no query provided"
    }

    # Print JSON result to stdout
    print(json.dumps(result))

if __name__ == "__main__":
    main()
