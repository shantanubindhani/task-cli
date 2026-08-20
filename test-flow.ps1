# test-flow.ps1
# End-to-end test runner for the task CLI.
# Run from the project root: .\test-flow.ps1

$ErrorActionPreference = "Stop"
$dbPath = "$env:USERPROFILE\.task\tasks.db"
$binary = ".\bin\task.exe"

$script:passCount = 0
$script:failCount = 0

function Check($description, $actualOutput, $expectedSubstring) {
    $joined = ($actualOutput -join "`n")
    if ($joined -match [regex]::Escape($expectedSubstring)) {
        Write-Host "  PASS: $description" -ForegroundColor Green
        $script:passCount++
    } else {
        Write-Host "  FAIL: $description" -ForegroundColor Red
        Write-Host "    expected to contain: $expectedSubstring"
        Write-Host "    actual output:"
        $joined -split "`n" | ForEach-Object { Write-Host "      $_" }
        $script:failCount++
    }
}

function CheckNot($description, $actualOutput, $forbiddenSubstring) {
    $joined = ($actualOutput -join "`n")
    if ($joined -notmatch [regex]::Escape($forbiddenSubstring)) {
        Write-Host "  PASS: $description" -ForegroundColor Green
        $script:passCount++
    } else {
        Write-Host "  FAIL: $description" -ForegroundColor Red
        Write-Host "    expected NOT to contain: $forbiddenSubstring"
        Write-Host "    actual output:"
        $joined -split "`n" | ForEach-Object { Write-Host "      $_" }
        $script:failCount++
    }
}

function Reset {
    Remove-Item $dbPath -ErrorAction SilentlyContinue
}

Write-Host "=== RESET ===" -ForegroundColor Cyan
Reset

Write-Host "=== BUILD ===" -ForegroundColor Cyan
go build -o bin\task.exe .\cmd\task
if ($LASTEXITCODE -ne 0) {
    Write-Host "Build failed, aborting tests." -ForegroundColor Red
    exit 1
}

Write-Host "=== SETUP DATA ===" -ForegroundColor Cyan
& $binary add Launch website | Out-Null
& $binary add Plan vacation | Out-Null
& $binary set 1 | Out-Null
& $binary add Write copy | Out-Null
& $binary add Design homepage | Out-Null
& $binary main | Out-Null
& $binary add Book flights | Out-Null

Write-Host "=== TEST: add ===" -ForegroundColor Cyan
$out = & $binary add Standalone main task
Check "add creates a new main task with next id" $out "task 'Standalone main task' added"

Write-Host "=== TEST: set / main ===" -ForegroundColor Cyan
$out = & $binary set 1
Check "set switches context to a valid main task" $out "current: [1]"

$out = & $binary set 999
Check "set rejects an invalid main task id" $out "No main task with this ID"

$out = & $binary main
Check "main clears context back to root" $out "current: main"

Write-Host "=== TEST: mod ===" -ForegroundColor Cyan
$out = & $binary mod 1 Relaunch website
Check "mod renames a main task and shows old -> new" $out "'Launch website' -> 'Relaunch website'"

$out = & $binary mod 1.1 Write homepage copy
Check "mod renames a subtask" $out "-> 'Write homepage copy'"

$out = & $binary mod 999 should fail
Check "mod rejects an invalid id" $out "No task with this ID"

Write-Host "=== TEST: done (no subtasks) ===" -ForegroundColor Cyan
$out = & $binary done 3
Check "done marks a main task with no subtasks, no prompt" $out "marked done"

Write-Host "=== TEST: done (open subtasks, decline) ===" -ForegroundColor Cyan
$out = "n" | & $binary done 1
Check "done prompts when subtasks are open" $out "subtask(s) still open"
Check "done cancels on decline" $out "cancelled"

Write-Host "=== TEST: done a subtask directly ===" -ForegroundColor Cyan
$out = & $binary done 1.1
Check "done marks a single subtask complete" $out "marked done (1/2 subtasks complete)"

Write-Host "=== TEST: done already-done guard ===" -ForegroundColor Cyan
$out = & $binary done 1.1
Check "done refuses to re-mark an already-done task" $out "is already marked done"

Write-Host "=== TEST: done (open subtasks, confirm + cascade) ===" -ForegroundColor Cyan
$out = "y" | & $binary done 1
Check "done cascades to remaining open subtasks on confirm" $out "subtask(s) also marked done"

Write-Host "=== TEST: restore ===" -ForegroundColor Cyan
$out = & $binary restore 1.2
Check "restore reopens a subtask and cascades parent reopen" $out "also reopened"

$out = & $binary done 1.2
Check "re-completing a restored subtask works cleanly" $out "marked done"

# both subtasks (1.1, 1.2) are now done again, so task 1 can be re-completed with no prompt
$out = & $binary done 1
Check "main task re-completes cleanly once all subtasks are done again" $out "marked done"

$out = & $binary restore 1
Check "restore on a main task does not touch subtasks" $out "restored to open"

$out = & $binary done 1.2
Check "subtask completed before parent restore remains done" $out "is already marked done"

Write-Host "=== TEST: del blocked by open subtasks ===" -ForegroundColor Cyan
& $binary set 2 | Out-Null
& $binary add Book hotel | Out-Null
& $binary main | Out-Null
$out = & $binary del 2
Check "del refuses when subtasks are open" $out "Cannot delete"

Write-Host "=== TEST: del cascades when subtasks are done ===" -ForegroundColor Cyan
& $binary done 2.1 | Out-Null
$out = & $binary del 2
Check "del archives a main task with completed subtasks" $out "deleted (archived)"

Write-Host "=== TEST: del with no id removes most recent ===" -ForegroundColor Cyan
& $binary add Most recent one | Out-Null
$out = & $binary del
Check "del with no args removes the most recently created task" $out "'Most recent one' deleted"

Write-Host "=== TEST: list / pagination ===" -ForegroundColor Cyan
$out = & $binary list
Check "list shows page info footer" $out "Page 1 of"

Write-Host "=== TEST: list context-aware headers ===" -ForegroundColor Cyan
$out = & $binary list
Check "list (root) shows pending header" $out "Current Pending Task List"

& $binary set 1 | Out-Null
$out = & $binary list
Check "list (sub-context) shows subtasks header" $out "Subtasks of [1]"
& $binary main | Out-Null

Write-Host "=== TEST: list --all ===" -ForegroundColor Cyan
$out = & $binary list --all
Check "list --all shows all header" $out "All Tasks"
Check "list --all shows page footer" $out "Page 1 of"

Write-Host "=== TEST: list --done ===" -ForegroundColor Cyan
$out = & $binary list --done
Check "list --done shows completed header" $out "Completed Tasks"

Write-Host "=== TEST: list --all --done together ===" -ForegroundColor Cyan
$out = & $binary list --all --done
Check "list --all --done shows all header (--all wins)" $out "All Tasks"

Write-Host "=== TEST: list context-aware with flags ===" -ForegroundColor Cyan
& $binary set 1 | Out-Null
$out = & $binary list --all
Check "list --all in sub-context shows subtasks header" $out "All Subtasks of [1]"
$out = & $binary list --done
Check "list --done in sub-context shows completed subtasks header" $out "Completed Subtasks of [1]"
& $binary main | Out-Null

Write-Host "=== TEST: show single task ===" -ForegroundColor Cyan
$out = & $binary 1
Check "show displays a main task with subtasks nested" $out "[1]"

$out = & $binary 999
Check "show reports missing task cleanly" $out "No task with this ID"

Write-Host "=== TEST: report ===" -ForegroundColor Cyan
$out = & $binary report week
Check "report shows completed tasks within the window" $out "Tasks completed in the last week"
Check "report shows a computed duration, not 'unknown'" $out "took"
CheckNot "report duration is never reported as unknown" $out "took unknown"

$out = & $binary report day
Check "report supports the 'day' window" $out "Tasks completed in the last day"

$out = & $binary report month
Check "report supports the 'month' window" $out "Tasks completed in the last month"

$out = & $binary report quarter
Check "report supports the 'quarter' window" $out "Tasks completed in the last quarter"

$out = & $binary report half
Check "report supports the 'half' window" $out "Tasks completed in the last half"

$out = & $binary report year
Check "report supports the 'year' window" $out "Tasks completed in the last year"

$out = & $binary report bogus
Check "report rejects an unknown window keyword" $out "unknown window"

$out = & $binary report week
Check "report shows a page info footer" $out "Page 1 of"

Write-Host "=== TEST: version ===" -ForegroundColor Cyan
$out = & $binary -v
Check "-v prints version" $out "task "
$out = & $binary --version
Check "--version prints version" $out "task "

Write-Host "=== TEST: help ===" -ForegroundColor Cyan
$out = & $binary help
Check "help lists the add command" $out "ADDING TASKS"
Check "help lists the report command" $out "REPORTS"

$out = & $binary --help
Check "--help prints the same reference" $out "USAGE"

$out = & $binary -h
Check "-h prints the same reference" $out "USAGE"

Write-Host "=== TEARDOWN ===" -ForegroundColor Cyan
Reset

Write-Host ""
Write-Host "=== RESULTS: $script:passCount passed, $script:failCount failed ===" -ForegroundColor $(if ($script:failCount -eq 0) { "Green" } else { "Red" })

if ($script:failCount -gt 0) {
    exit 1
}
