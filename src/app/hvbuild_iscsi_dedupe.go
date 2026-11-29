package main

import (
	"fmt"
	"strings"
)

// Duplicate persistent iSCSI logins (2026-11-29, owner: the first node ended
// up with an extra login for one path and it had to be removed by hand with
// iscsicli). The storage step never removes anything; this separate per-node
// step lists every path that has more than one persistent login and, after
// the usual preview and approval, removes the extra ones with iscsicli
// RemovePersistentTarget, keeping one login per path. It never removes the
// last login of a path: each removal reads the logins again first and
// stops when that path has only one left.

// hvBuildISCSIDedupePrefix names the per-node step ("iscsidedupe:HV02").
const hvBuildISCSIDedupePrefix = "iscsidedupe:"

// hvBuildISCSIDedupeNode returns the node a duplicate-login step names, or "".
func hvBuildISCSIDedupeNode(id string) string {
	if !strings.HasPrefix(id, hvBuildISCSIDedupePrefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(id, hvBuildISCSIDedupePrefix))
}

// hvBuildISCSIDedupeStep is the per-node step that removes duplicate
// persistent logins on one node.
func hvBuildISCSIDedupeStep(full hvBuildPlan, id string) (hvBuildStepInfo, bool) {
	name := hvBuildISCSIDedupeNode(id)
	if name == "" {
		return hvBuildStepInfo{}, false
	}
	node, found := hvBuildNodeByName(hvBuildActive(full), name)
	if !found || node.Name == "" {
		return hvBuildStepInfo{}, false
	}
	step := hvBuildStepInfo{
		ID:     hvBuildISCSIDedupePrefix + node.Name,
		Title:  "Remove duplicate persistent logins on " + node.Name,
		Detail: "Removes the extra persistent iSCSI logins of each path on " + node.Name + " only, keeping one login per path. Connected sessions stay connected until the node restarts.",
		Where:  hvWhereEach,
	}
	if full.Storage.Kind != "iscsi" {
		step.Missing = "The plan does not use iSCSI storage."
	}
	return step, true
}

// hvBuildISCSIDedupeScript lists one change per extra login. Each change
// reads the logins again, refuses to remove the last one of its path and
// checks that exactly one login went.
func hvBuildISCSIDedupeScript() string {
	return fmt.Sprintf(`
$persistent = Get-PersistentLogins
if (-not $persistent.ok) { Block ('The persistent iSCSI logins could not be read (' + $persistent.error + '). Nothing can be removed safely.') }
else {
    $groups = @($persistent.list | Group-Object -Property { [string]$_['key'] })
    $extra = @($groups | Where-Object { $_.Count -gt 1 })
    if ($extra.Count -eq 0) { Note ([string]$persistent.list.Count + ' persistent iSCSI login(s), one per path. Nothing to remove.') }
    foreach ($group in $extra) {
        $first = $group.Group[0]
        $from = $(if ($first.initiator) { ' from ' + $first.initiator } elseif ($first.portNumber) { ' from initiator port ' + $first.portNumber } else { '' })
        Note ('Path ' + $first.target + ' at ' + $first.portal + $from + ': ' + $group.Count + ' persistent logins; ' + ($group.Count - 1) + ' extra, one stays.')
        $number = 0
        foreach ($login in @($group.Group | Select-Object -Skip 1)) {
            $number++
            $text = %s + ' ' + $number + ' of ' + ($group.Count - 1) + ' to ' + $login.target + ' at ' + $login.portal + $from + ' (iscsicli RemovePersistentTarget ' + $login.instance + ' ' + $login.target + ' ' + $login.portNumber + ' ' + $login.portal + ' ' + $login.socket + '; one login stays)'
            Plan-Change $text {
                param($x)
                $now = @((Get-PersistentLogins).list | Where-Object { [string]$_['key'] -eq $x.key })
                if ($now.Count -le 1) { throw ('Only ' + $now.Count + ' persistent login is left for this path, so nothing was removed: the last login of a path is never removed.') }
                $iscsicli = Join-Path $env:SystemRoot 'System32\iscsicli.exe'
                $out = Invoke-Quiet $iscsicli @('RemovePersistentTarget', $x.instance, $x.target, $x.portNumber, $x.portal, $x.socket)
                $code = $LASTEXITCODE
                $after = @((Get-PersistentLogins).list | Where-Object { [string]$_['key'] -eq $x.key })
                if ($after.Count -eq 0) { throw ('iscsicli removed every login of this path. Add one back now: Connect-IscsiTarget -NodeAddress ''' + $x.target + ''' -TargetPortalAddress ' + $x.portal + ' -IsPersistent $true') }
                if ($after.Count -ne $now.Count - 1) { throw ('iscsicli answered ' + $code + ' (' + (($out | Select-Object -Last 2) -join ' ') + '), and the path still has ' + $after.Count + ' persistent logins.') }
                'Removed one; ' + $after.Count + ' persistent login(s) left for this path.'
            } @{ key = [string]$login.key; instance = [string]$login.instance; target = [string]$login.target; portNumber = [string]$login.portNumber; portal = [string]$login.portal; socket = [string]$login.socket }
        }
    }
}
`, vmPSQuote("Remove the duplicate persistent iSCSI login"))
}
