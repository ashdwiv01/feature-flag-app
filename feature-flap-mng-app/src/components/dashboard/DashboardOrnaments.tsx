import {
  OrnamentBarsIcon,
  OrnamentCircleIcon,
  OrnamentDiamondIcon,
  OrnamentStarIcon,
} from "./icons";

function DashboardOrnaments() {
  return (
    <div className="ornaments" aria-hidden="true">
      <OrnamentStarIcon className="ornament o1" />
      <OrnamentBarsIcon className="ornament o2" />
      <OrnamentCircleIcon className="ornament o3" />
      <OrnamentDiamondIcon className="ornament o4" />
    </div>
  );
}

export default DashboardOrnaments;
