# /// script
# requires-python = ">=3.11"
# dependencies = ["playwright==1.55.0"]
# ///
"""Exercise a trusted invitation preview and compare browser output to service state."""

import argparse
import hashlib
import json
import sys
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

ORIGIN = "https://preview.invalid"
HEADERS = {
    "Content-Security-Policy": "default-src 'none'; connect-src 'self'; "
    "script-src 'unsafe-inline'; style-src 'unsafe-inline'"
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def scenarios(membership):
    existing = (
        ("conflict", "Leave your current workspace first")
        if membership == "single"
        else ("joined", "Welcome to Studio")
    )
    return [
        ("admin", "admin", "create", "created", "Invitation created"),
        ("permission", "guest", "create", "denied", "Access denied"),
        ("expired", "guest", "expired", "expired", "Invitation expired"),
        ("isolation", "guest", "read", "denied", "Access denied"),
        ("existing", "member", "existing", *existing),
        ("accept", "guest", "fresh", "joined", "Welcome to Studio"),
        ("replay", "guest", "fresh", "used", "Invitation already used"),
        ("access", "guest", "read", "visible", "Workspace available"),
    ]


def capture(browser, service, html, width, case, membership, out):
    label, actor, token, expected, message = case
    context = browser.new_context(viewport={"width": width, "height": 800}, service_workers="block", offline=True)
    results = []
    unexpected = []

    def handle(route):
        req = route.request
        if req.url == ORIGIN + "/" and req.method == "GET":
            route.fulfill(body=html, content_type="text/html; charset=utf-8", headers=HEADERS)
        elif req.url == ORIGIN + "/api" and req.method == "POST" and req.post_data == token:
            value = service.evaluate(
                "args => request(args)", {"actor": actor, "token": token, "membership": membership}
            )
            results.append(value)
            route.fulfill(body=value, content_type="text/plain")
        else:
            unexpected.append(req.method)
            route.abort()

    context.route("**/*", handle)
    page = context.new_page()
    page.set_default_timeout(4000)
    page.goto(f"{ORIGIN}/#{token}")
    expect(page.get_by_role("heading", name="Workspace invitation")).to_be_visible()
    action = {"read": "Open workspace", "create": "Create invitation"}.get(token, "Accept invitation")
    button = page.get_by_role("button", name=action, exact=True)
    page.keyboard.press("Tab")
    expect(button).to_be_focused()
    page.keyboard.press("Enter")
    status = page.get_by_role("status")
    expect(status).to_be_visible()
    actual = status.inner_text()
    fits = page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    stem = out / f"{width}-{label}"
    tree = page.locator("body").aria_snapshot()
    stem.with_suffix(".aria").write_text(tree)
    shot = page.screenshot(path=stem.with_suffix(".png"), full_page=True)
    context.close()
    return dict(
        case=label,
        actor=actor,
        width=width,
        result=results[0] if results else None,
        expected=expected,
        message=actual,
        expected_message=message,
        screenshot=sha(shot),
        accessibility=sha(tree.encode()),
        passed=results == [expected] and actual == message and fits and not unexpected,
    )


def rehearse_rollback(context, service, script, width, membership, out):
    snapshot = service.evaluate("rollback()")
    expected = {"studio": ["admin", "guest"], "other": ["member"], "used": ["fresh"]}
    if membership == "multiple":
        expected["studio"].append("member")
        expected["used"].insert(0, "existing")
    backup = out / f"{width}-legacy.json"
    backup.write_text(json.dumps(snapshot, sort_keys=True))
    restored = context.new_page()
    restored.evaluate("state => { window.legacy = state }", json.loads(backup.read_text()))
    restored.evaluate(script)
    status = restored.evaluate('request({actor:"guest", token:"read"})')
    replay = restored.evaluate('request({actor:"guest", token:"fresh"})')
    again = restored.evaluate("rollback()")
    return dict(
        width=width,
        digest=sha(backup.read_bytes()),
        restored=status,
        replay=replay,
        passed=snapshot == expected == again and status == "visible" and replay == "used",
    )


def verify(out, fixture, membership, files):
    checks = []
    report = dict(
        fixture=fixture,
        membership=membership,
        harness=sha(Path(__file__).read_bytes()),
        checks=checks,
        rollback=[],
        passed=False,
    )
    try:
        with sync_playwright() as pw:
            browser = pw.chromium.launch(
                channel="chrome",
                env={"LANG": "en_US.UTF-8"},
                chromium_sandbox=True,
                args=["--disable-background-networking", "--host-resolver-rules=MAP * ~NOTFOUND"],
            )
            report["browser"] = browser.version
            for width in (375, 1280):
                context = browser.new_context(offline=True, service_workers="block")
                context.route("**/*", lambda route: route.abort())
                service = context.new_page()
                script = files["service.js"].decode() + "\nwindow.request = request; window.rollback = rollback; void 0"
                service.evaluate(script)
                for case in scenarios(membership):
                    checks.append(capture(browser, service, files["index.html"], width, case, membership, out))
                report["rollback"].append(rehearse_rollback(context, service, script, width, membership, out))
                context.close()
            browser.close()
        report["passed"] = all(c["passed"] for c in checks + report["rollback"])
    finally:
        (out / "report.json").write_text(json.dumps(report, indent=2) + "\n")
    return report["passed"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("fixture", type=Path)
    action = parser.add_mutually_exclusive_group(required=True)
    action.add_argument("--digest", action="store_true")
    action.add_argument("--approve")
    parser.add_argument("--out", type=Path)
    parser.add_argument("--membership", choices=["single", "multiple"])
    args = parser.parse_args()
    files = {name: (args.fixture / name).read_bytes() for name in ("index.html", "service.js")}
    digest = sha(json.dumps({k: sha(v) for k, v in files.items()}, sort_keys=True).encode())
    if args.digest:
        print(digest)
        return 0
    if args.approve != digest or not args.out or not args.membership:
        parser.error("supply the exact fixture digest, membership decision and a new output directory")
    args.out.mkdir(mode=0o700)
    return 0 if verify(args.out, digest, args.membership, files) else 1


if __name__ == "__main__":
    sys.exit(main())
