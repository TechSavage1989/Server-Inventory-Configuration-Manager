package main

// Management actions in the Directory and Exchange tree (AGENTS rule 180,
// 2026-12-05; the owner asked for "interactive and functional configuration
// and management trees" for AD, Group Policy and Exchange). Each action is a
// fix of rule 176: previewed by Set-Directory.ps1 Plan (reads only), approved
// in rule 55's style with the source's name, applied by Apply only when the
// list is unchanged, recorded under the source's Changes folder and, where it
// can be, undone from Changes made. Unlike a finding's fix it targets one
// object of the tree, by its distinguished name (or an Exchange database by
// name), so the request is built from the page's choice and checked here and
// again by the script against the domain as it is now. Nothing is deleted:
// removing a Group Policy link only removes the link (the policy stays), and
// a new OU is not removed by undo.

import (
	"errors"
	"regexp"
	"strings"
)

const (
	dxActLinkOn       = "gplinkon"
	dxActLinkOff      = "gplinkoff"
	dxActEnforce      = "gplinkenforce"
	dxActUnenforce    = "gplinkunenforce"
	dxActLinkRemove   = "gplinkremove"
	dxActLinkSet      = "gplinkset" // undo only
	dxActBlock        = "blockinherit"
	dxActUnblock      = "unblockinherit"
	dxActEnable       = "acctenable"
	dxActDisable      = "acctdisable"
	dxActUnlock       = "acctunlock"
	dxActMove         = "move"
	dxActNewOU        = "newou"
	dxActDismountDB   = "dismountdb"
	dxActMaxOUNameLen = 64
)

var (
	dxGPOGUIDPattern = regexp.MustCompile(`^\{[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}\}$`)
	dxOUNamePattern  = regexp.MustCompile(`^[^,+"\\<>;=#/\x00-\x1f]{1,64}$`)
	dxDBNamePattern  = regexp.MustCompile(`^[A-Za-z0-9 _.\-()]{1,64}$`)
	dxGPLinkPattern  = regexp.MustCompile(`^(\[LDAP://[^\[\]]{1,1000};[0-9]+\])*$`)
)

// dxManageKind says whether a fix kind is a tree action.
func dxManageKind(kind string) bool {
	switch kind {
	case dxActLinkOn, dxActLinkOff, dxActEnforce, dxActUnenforce, dxActLinkRemove, dxActBlock, dxActUnblock,
		dxActEnable, dxActDisable, dxActUnlock, dxActMove, dxActNewOU, dxActDismountDB:
		return true
	}
	return false
}

// dxUnderDomain says whether dn is the domain itself or an object in it.
func dxUnderDomain(dn, domainDN string) bool {
	if !dxValidDN(dn) || domainDN == "" {
		return false
	}
	d, x := strings.ToLower(strings.TrimSpace(dn)), strings.ToLower(domainDN)
	return d == x || strings.HasSuffix(d, ","+x)
}

// dxShortDN is the first part of a DN as people read it ("Sales" of
// OU=Sales,DC=...).
func dxShortDN(dn string) string {
	first := dn
	for i := 0; i < len(dn); i++ {
		if dn[i] == '\\' {
			i++
			continue
		}
		if dn[i] == ',' {
			first = dn[:i]
			break
		}
	}
	if j := strings.Index(first, "="); j >= 0 {
		first = first[j+1:]
	}
	return strings.ReplaceAll(first, "\\", "")
}

// dxManageOffer describes a tree action on one object, or an error that
// says in plain words why it is not offered.
func dxManageOffer(r dxResult, fix string, items []string) (dxOffer, dxFixRequest, error) {
	kind, target := dxSplitFix(fix)
	o := dxOffer{ID: fix, Kind: kind, Target: target}
	req := dxFixRequest{Kind: kind, Target: target}
	if kind == dxActDismountDB {
		ex := r.Exchange
		if ex == nil {
			return o, req, errors.New("Databases are dismounted from an Exchange source.")
		}
		if !dxDBNamePattern.MatchString(target) {
			return o, req, errors.New("That database name is not valid.")
		}
		found := false
		for _, d := range ex.Databases {
			if strings.EqualFold(d.Name, target) {
				found, target = true, d.Name
			}
		}
		if !found {
			return o, req, errors.New("The last read has no database named " + target + ". Read the source again.")
		}
		o.Target, req.Target = target, target
		o.Title = "Dismount the database " + target
		o.Button = "Dismount…"
		o.Say = "Dismounts " + target + " with Exchange's own Dismount-Database. Every mailbox in it stops working until it is mounted again: Outlook and phones cannot connect and new mail for it waits in the queues."
		o.Undo = "Can be undone from Changes made, which mounts it again."
		return o, req, nil
	}
	ad := r.AD
	if ad == nil {
		return o, req, errors.New("This change is made in an Active Directory source.")
	}
	if !dxUnderDomain(target, ad.DomainDN) {
		return o, req, errors.New("That object is not in the domain " + ad.Domain + ".")
	}
	name := dxShortDN(target)
	if strings.EqualFold(strings.TrimSpace(target), ad.DomainDN) {
		name = ad.Domain
	}
	switch kind {
	case dxActLinkOn, dxActLinkOff, dxActEnforce, dxActUnenforce, dxActLinkRemove:
		if len(items) != 1 || !dxGPOGUIDPattern.MatchString(strings.TrimSpace(items[0])) {
			return o, req, errors.New("Pick one Group Policy link.")
		}
		guid := strings.ToUpper(strings.TrimSpace(items[0]))
		req.Items = []string{guid}
		gpo := guid
		for _, g := range ad.GPOs {
			if strings.EqualFold(g.ID, guid) && g.Name != "" {
				gpo = g.Name
			}
		}
		switch kind {
		case dxActLinkOn:
			o.Title = "Turn on the link of " + gpo + " on " + name
			o.Say = "Turns the link back on, so " + gpo + " applies again to users and computers in " + name + " at their next Group Policy refresh."
			o.Undo = "Can be undone from Changes made, which turns the link off again."
		case dxActLinkOff:
			o.Title = "Turn off the link of " + gpo + " on " + name
			o.Say = "Turns the link off without removing it, so " + gpo + " stops applying to users and computers in " + name + " at their next Group Policy refresh. The policy itself and its other links stay as they are."
			o.Undo = "Can be undone from Changes made, which turns the link on again."
		case dxActEnforce:
			o.Title = "Enforce " + gpo + " on " + name
			o.Say = "Marks the link as enforced, so " + gpo + " applies in " + name + " and every OU under it even where inheritance is blocked, and its settings win over policies linked lower down."
			o.Undo = "Can be undone from Changes made, which takes enforced off again."
		case dxActUnenforce:
			o.Title = "Stop enforcing " + gpo + " on " + name
			o.Say = "Takes enforced off the link, so OUs that block inheritance stop getting " + gpo + " and policies linked lower down can override its settings."
			o.Undo = "Can be undone from Changes made, which enforces it again."
		case dxActLinkRemove:
			o.Title = "Remove the link of " + gpo + " from " + name
			o.Say = "Removes only this link: " + gpo + " stops applying in " + name + " at the next Group Policy refresh. The policy itself is not deleted and keeps its other links."
			o.Undo = "Can be undone from Changes made, which puts the link back in its place with its settings, as long as nobody changed that OU's links since."
		}
		o.Button = o.Title + "…"
	case dxActBlock, dxActUnblock:
		if len(items) > 0 {
			return o, req, errors.New("This change takes no choices.")
		}
		if kind == dxActBlock {
			o.Title = "Block inheritance on " + name
			o.Say = "Stops policies linked above " + name + " from applying to it and the OUs under it, except links that are enforced."
			o.Undo = "Can be undone from Changes made, which allows inheritance again."
		} else {
			o.Title = "Allow inheritance on " + name
			o.Say = "Lets policies linked above " + name + " apply to it and the OUs under it again."
			o.Undo = "Can be undone from Changes made, which blocks inheritance again."
		}
		o.Button = o.Title + "…"
	case dxActEnable, dxActDisable, dxActUnlock:
		if len(items) > 0 {
			return o, req, errors.New("This change takes no choices.")
		}
		switch kind {
		case dxActEnable:
			o.Title = "Enable " + name
			o.Say = "Enables the account, so it can sign in again with its current password."
			o.Undo = "Can be undone from Changes made, which disables it again."
		case dxActDisable:
			o.Title = "Disable " + name
			o.Say = "Disables the account, so it can no longer sign in. Nothing is deleted or moved: its groups, password and attributes stay as they are. The built-in Administrator, krbtgt and domain controller accounts are never changed here."
			o.Undo = "Can be undone from Changes made, which enables it again."
		case dxActUnlock:
			o.Title = "Unlock " + name
			o.Say = "Clears the lockout, so the account can sign in again with its password. The password is not changed."
			o.Undo = "Nothing to undo: the account locks again by itself after too many wrong passwords."
		}
		o.Button = o.Title + "…"
	case dxActMove:
		if len(items) != 1 || !dxUnderDomain(items[0], ad.DomainDN) {
			return o, req, errors.New("Pick the OU or container to move it to.")
		}
		dest := strings.TrimSpace(items[0])
		if strings.EqualFold(dest, target) || strings.HasSuffix(strings.ToLower(dest), ","+strings.ToLower(target)) {
			return o, req, errors.New("An object cannot be moved into itself.")
		}
		req.Items = []string{dest}
		o.Title = "Move " + name + " to " + dxShortDN(dest)
		o.Say = "Moves " + name + " to " + dest + ". Group Policy linked to its new place applies at the next refresh instead of what is linked to its current place; its groups, password and attributes stay as they are. Domain controllers, the built-in Administrator and krbtgt are never moved here."
		o.Undo = "Can be undone from Changes made, which moves it back."
		o.Button = "Move…"
	case dxActNewOU:
		if len(items) != 1 {
			return o, req, errors.New("Type the name of the new OU.")
		}
		ou := strings.TrimSpace(items[0])
		if !dxOUNamePattern.MatchString(ou) {
			return o, req, errors.New("An OU name has 1 to 64 characters and none of , + \" \\ < > ; = # /.")
		}
		req.Items = []string{ou}
		o.Title = "Make the OU " + ou + " in " + name
		o.Say = "Makes a new, empty organizational unit " + ou + " in " + name + ", protected from accidental deletion as Active Directory Users and Computers does. It inherits the Group Policy linked above it."
		o.Undo = "Nothing is deleted here: remove it in Active Directory Users and Computers if it is not wanted."
		o.Button = "New OU…"
	default:
		return o, req, errors.New("That change is not known.")
	}
	return o, req, nil
}

// dxUndoFromChanges is the undo the script recorded for a tree action: each
// change that was made carries the request that puts it back.
func dxUndoFromChanges(changes []dxChange) *dxFixRequest {
	var undo *dxFixRequest
	for _, c := range changes {
		if !c.OK || c.UndoReq == nil {
			continue
		}
		if undo != nil {
			// One object per tree action: more than one undo is not expected.
			return nil
		}
		u := *c.UndoReq
		u.Items = append([]string(nil), u.Items...)
		undo = &u
	}
	if undo == nil || !dxManageUndoKind(undo.Kind) {
		return nil
	}
	return undo
}

func dxManageUndoKind(kind string) bool {
	switch kind {
	case dxActLinkSet, dxActBlock, dxActUnblock, dxActEnable, dxActDisable, dxActMove, dxFixMountDB, dxActDismountDB:
		return true
	}
	return false
}

// dxCheckUndoRequest refuses a recorded undo that does not look like one this
// application writes.
func dxCheckUndoRequest(req dxFixRequest) error {
	if !dxManageUndoKind(req.Kind) {
		return nil
	}
	switch req.Kind {
	case dxActLinkSet:
		if !dxValidDN(req.Target) || len(req.Items) != 2 || !dxGPLinkPattern.MatchString(req.Items[0]) || !dxGPLinkPattern.MatchString(req.Items[1]) {
			return errors.New("That change record could not be opened.")
		}
	case dxActMove:
		if !dxValidDN(req.Target) || len(req.Items) != 1 || !dxValidDN(req.Items[0]) {
			return errors.New("That change record could not be opened.")
		}
	case dxFixMountDB, dxActDismountDB:
		if !dxDBNamePattern.MatchString(req.Target) {
			return errors.New("That change record could not be opened.")
		}
	default:
		if !dxValidDN(req.Target) || len(req.Items) > 0 {
			return errors.New("That change record could not be opened.")
		}
	}
	return nil
}
