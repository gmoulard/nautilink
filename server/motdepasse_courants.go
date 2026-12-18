package main

import "strings"

// motsDePasseCourants : mots de passe parmi les plus employés, refusés à la
// création et au changement (RG-CPT-17, TODO-4.77) ; comparés sans
// distinction de majuscules.
var motsDePasseCourants = map[string]bool{}

func init() {
	for _, m := range strings.Fields(`
12345678 123456789 1234567890 12341234 11111111 00000000 88888888 87654321
password password1 password123 passw0rd motdepasse motdepasse1 motdepasse123
azertyuiop azerty123 azertyui qwertyuiop qwerty123 qwertyui 1q2w3e4r 1qaz2wsx
iloveyou jetaime123 soleil123 bonjour123 doudou123 chouchou loulou123 marseille
liberte123 nautilink nautilink1 bateau123 voilier1 sailing1 sunshine princess
football baseball welcome1 admin123 administrateur abc12345 abcd1234 letmein1
trustno1 superman dragon123 monkey123 starwars 123123123 147258369 159753456
aaaaaaaa abcdefgh azertyuiop1 qwertz123 changeme`) {
		motsDePasseCourants[m] = true
	}
}

func motDePasseCourant(mdp string) bool {
	return motsDePasseCourants[strings.ToLower(mdp)]
}
