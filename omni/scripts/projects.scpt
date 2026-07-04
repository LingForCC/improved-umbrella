-- projects.scpt — AppleScript that runs inside OmniFocus.
-- Returns a JSON string describing every project in the default document.
--
-- We build JSON by hand (no AppleScript JSON library needed) and emit it on
-- stdout, where Go reads and unmarshals it. This keeps "JSON is the contract"
-- from omnifocus-go-cli-approach.md while using the transport that actually
-- works reliably against OmniFocus (the OmniJS evaluateJavaScript bridge is
-- not exposed to Apple Events on this install).

on jsonString(s)
	-- escape backslash, double-quote, control chars; preserve UTF-8
	set out to ""
	repeat with ch in (characters of s)
		set c to id of ch
		if c = 92 then
			set out to out & "\\\\"
		else if c = 34 then
			set out to out & "\\\""
		else if c = 10 then
			set out to out & "\\n"
		else if c = 13 then
			set out to out & "\\r"
		else if c = 9 then
			set out to out & "\\t"
		else if c < 32 then
			set out to out & "\\u" & hex4(c)
		else
			set out to out & ch
		end if
	end repeat
	return out
end jsonString

on hex4(n)
	-- zero-padded 4-digit uppercase hex, for \u escapes
	set digits to "0123456789ABCDEF"
	set s to ""
	repeat 4 times
		set s to (character ((n mod 16) + 1) of digits) & s
		set n to n div 16
	end repeat
	return s
end hex4

on statusName(theStatus)
	-- OmniFocus status serializes as "active status", "on hold status", etc.
	-- Strip the trailing " status" and map "on hold" -> "on-hold".
	-- (NB: do not name the param "st" — AppleScript treats it as the "string"
	-- type abbreviation and the parser rejects it as a parameter name.)
	set raw to theStatus as text
	set trimmed to raw
	if raw ends with " status" then
		set trimmed to text 1 thru ((length of raw) - (length of " status")) of raw
	end if
	if trimmed is "on hold" then return "on-hold"
	return trimmed
end statusName

tell application "OmniFocus"
	tell default document
		-- "flattened projects" recurses into folders; plain "projects" returns
		-- only the document-root projects (omitting everything inside folders).
		set ps to flattened projects
		set chunks to {}
		repeat with p in ps
			set pID to id of p
			set pName to my jsonString(name of p)
			set pStatus to my statusName(status of p)
			set pFlagged to flagged of p
			set pTaskCount to count of flattened tasks of p
			try
				set pFolder to my jsonString(name of container of p)
			on error
				set pFolder to ""
			end try
			set pNote to my jsonString(note of p)
			set flagStr to "false"
			if pFlagged then set flagStr to "true"
			set end of chunks to "{\"id\":\"" & pID & "\",\"name\":\"" & pName & "\",\"status\":\"" & pStatus & "\",\"taskCount\":" & pTaskCount & ",\"folder\":\"" & pFolder & "\",\"flagged\":" & flagStr & ",\"note\":\"" & pNote & "\"}"
		end repeat
		set AppleScript's text item delimiters to ","
		set body to chunks as text
		set AppleScript's text item delimiters to ""
		return "[" & body & "]"
	end tell
end tell
