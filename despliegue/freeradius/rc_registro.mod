# Registro de autenticaciones de RadiusControl: una línea por login, con los
# campos separados por tabulador. Los valores que escribe el cliente van con
# codificación de URL para que no puedan romper el formato.
linelog rc_registro {
	filename = /registro/auth.log
	permissions = 0640
	escape_filenames = no
	format = "%l\t%{control:Tmp-String-1}\t%{urlquote:%{User-Name}}\t%{%{Packet-Src-IP-Address}:-%{Packet-Src-IPv6-Address}}\t%{urlquote:%{client:shortname}}\t%{urlquote:%{NAS-Identifier}}\t%{%{NAS-IP-Address}:-%{NAS-IPv6-Address}}\t%{urlquote:%{Calling-Station-Id}}\t%{control:Tmp-String-0}\t%{urlquote:%{reply:Mikrotik-Group}}\t%{urlquote:%{Module-Failure-Message}}\t%{control:Tmp-String-2}"
}

# Registro de accounting: una línea por aviso del router (Start, Stop,
# Interim-Update, Accounting-On/Off), con la hora del servidor al recibirlo. De
# aquí sale cuándo terminó cada sesión de WinBox, SSH o WebFig y cuánto duró.
# Sustituye al módulo «detail» de la configuración base, que escribiría un
# archivo por router y día sin límite. Mismo formato que rc_registro.
linelog rc_registro_acct {
	filename = /registro/acct.log
	permissions = 0640
	escape_filenames = no
	format = "%l\t%{Acct-Status-Type}\t%{urlquote:%{User-Name}}\t%{%{Packet-Src-IP-Address}:-%{Packet-Src-IPv6-Address}}\t%{urlquote:%{client:shortname}}\t%{%{NAS-IP-Address}:-%{NAS-IPv6-Address}}\t%{urlquote:%{Calling-Station-Id}}\t%{urlquote:%{Acct-Session-Id}}\t%{Acct-Session-Time}\t%{Acct-Terminate-Cause}"
}

#  Segunda comprobación MS-CHAP, solo para saber si una respuesta rechazada se
#  calculó con la contraseña vacía (ver rc_sondeo_mschap). Nunca da acceso: la
#  sección que la llama termina siempre en «reject».
mschap rc_mschap_vacia {
	use_mppe = no
}
