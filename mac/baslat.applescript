-- Hesty MT2 Mac penceresi: asıl işi yapan programı çalıştırır, ilerlemesini gösterir.
use framework "AppKit"
use scripting additions

on run
	set cekirdek to quoted form of (POSIX path of (path to me) & "Contents/Resources/hesty")
	set durum to do shell script "mktemp -t hesty"
	set surec to do shell script cekirdek & " -durum " & quoted form of durum & " >/dev/null 2>&1 & echo $!"
	activate
	set progress total steps to 100
	set progress completed steps to 0
	set progress description to "Preparing Hesty MT2"
	set progress additional description to ""
	try
		repeat
			delay 0.3
			set satir to do shell script "cat " & quoted form of durum
			set yer to offset of "|" in satir
			if yer > 0 then
				set bas to text 1 thru (yer - 1) of satir
				set metin to ""
				if yer < (length of satir) then set metin to text (yer + 1) thru -1 of satir
				if bas is "TAMAM" then exit repeat
				if bas is "HATA" then error metin number 9001
				set progress completed steps to (bas as integer)
				set progress additional description to metin
			end if
			-- Program beklenmedik biçimde kapandıysa sonsuza kadar bekleme
			if (do shell script "kill -0 " & surec & " 2>/dev/null && echo 1 || echo 0") is "0" then
				set satir to do shell script "cat " & quoted form of durum
				if satir starts with "TAMAM|" then exit repeat
				if satir starts with "HATA|" then error (text 6 thru -1 of satir) number 9001
				error "The launcher closed unexpectedly." number 9001
			end if
		end repeat
	on error metin number no
		do shell script "kill " & surec & " 2>/dev/null; rm -f " & quoted form of durum & "; true"
		if no is not -128 then
			activate
			display alert "The game could not be started" message metin & return & return & "Open the launcher again to continue where it stopped." as critical
		end if
		return
	end try
	do shell script "rm -f " & quoted form of durum
	-- macOS, açtığı oyun yaşadıkça kapanan başlatıcıyı da Dock'ta tutar; önce Dock'tan çekil
	current application's NSApplication's sharedApplication()'s setActivationPolicy:(current application's NSApplicationActivationPolicyAccessory)
end run
