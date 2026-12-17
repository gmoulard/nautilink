/// Angle du vent réel par rapport à la route (RG-NAV-44, RG-NAV-56, D-394) :
/// direction d'où vient le vent moins route au fond, ramené entre −180°
/// (exclu) et +180° ; positif : le vent vient de tribord, négatif : de
/// bâbord.
double angleVentReel(double directionVent, double route) {
  var a = (directionVent - route) % 360;
  if (a > 180) a -= 360;
  return a;
}
