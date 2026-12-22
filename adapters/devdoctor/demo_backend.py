#!/usr/bin/env python3

import json
import sys
import time

VERSION = "devdoctor/v1alpha1"
MAX_REQUEST_BYTES = 64 * 1024


def read_request() -> dict:
    payload = sys.stdin.buffer.read(
        MAX_REQUEST_BYTES + 1
    )

    if len(payload) > MAX_REQUEST_BYTES:
        raise ValueError("request too large")

    request = json.loads(payload)

    if not isinstance(request, dict):
        raise ValueError("invalid request")

    if request.get("version") != VERSION:
        raise ValueError("unsupported protocol version")

    target = request.get("target")

    if not isinstance(target, dict):
        raise ValueError("invalid target")

    required = (
        "context",
        "namespace",
        "kind",
        "name",
    )

    for field in required:
        value = target.get(field)

        if not isinstance(value, str) or not value:
            raise ValueError("invalid target field")

    return request


def build_response(request: dict) -> dict:
    target = request["target"]

    return {
        "version": VERSION,
        "target": target,
        "status": "INCONCLUSIVE",
        "complete": False,
        "evidence": [
            {
                "id": "E001",
                "source": "demo-backend",
                "subject": target["name"],
                "signal": "backendStatus",
                "value": "Live collectors not connected",
            }
        ],
        "findings": [],
    }


def main() -> int:
    mode = (
        sys.argv[1]
        if len(sys.argv) > 1
        else "normal"
    )

    try:
        request = read_request()

        if mode == "timeout":
            time.sleep(60)

        elif mode == "overflow":
            sys.stdout.write("x" * (2 * 1024 * 1024))
            return 0

        elif mode == "stderr-overflow":
            sys.stderr.write("x" * (128 * 1024))
            return 0

        elif mode == "invalid-json":
            print("unexpected debug output")
            return 0

        elif mode == "failure":
            print(
                "backend execution failed",
                file=sys.stderr,
            )
            return 1

        elif mode not in ("normal", "mismatch"):
            raise ValueError("unsupported mode")

        response = build_response(request)

        if mode == "mismatch":
            response["target"] = {
                **response["target"],
                "namespace": "production",
            }

        json.dump(
            response,
            sys.stdout,
            separators=(",", ":"),
            sort_keys=True,
        )

        sys.stdout.write("\n")

        return 0

    except (ValueError, TypeError, OSError):
        print(
            "invalid diagnostic request",
            file=sys.stderr,
        )
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
