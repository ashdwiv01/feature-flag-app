import type { SVGProps } from "react";

type IconProps = SVGProps<SVGSVGElement>;

export function BrandIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M5 3h3v18H5zM8 4h11l-2.2 4L19 12H8z" />
    </svg>
  );
}

export function SunIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M12 4V2M12 22v-2M4 12H2m20 0h-2M5.6 5.6L4.2 4.2m15.6 15.6-1.4-1.4M18.4 5.6l1.4-1.4M4.2 19.8l1.4-1.4M12 7a5 5 0 100 10 5 5 0 000-10z" />
    </svg>
  );
}

export function MoonIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M20.4 14.5A8.5 8.5 0 119.5 3.6 7 7 0 0020.4 14.5z" />
    </svg>
  );
}

export function TotalFlagsIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M5 4h3v16H5zM8 5h10l-2 4 2 4H8z" />
    </svg>
  );
}

export function EnabledIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M12 2a10 10 0 100 20 10 10 0 000-20zm-1 14l-4-4 1.4-1.4L11 13.2l4.6-4.6L17 10l-6 6z" />
    </svg>
  );
}

export function DisabledIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M12 2a10 10 0 100 20 10 10 0 000-20zm4.3 12.9L14.9 16 12 13.1 9.1 16l-1.4-1.4L10.6 12 7.7 9.1l1.4-1.4L12 10.6l2.9-2.9 1.4 1.4-2.9 2.9 2.9 2.9z" />
    </svg>
  );
}

export function CreateIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M4 14l8-10 8 10-5 0-3 6-3-6z" />
    </svg>
  );
}

export function GuideCreateIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M4 5h10v3H4zM4 10h16v3H4zM4 15h12v3H4z" />
    </svg>
  );
}

export function GuideDeployIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M4 18l7-7 3 3 6-6" />
      <path d="M15 8h5v5" />
    </svg>
  );
}

export function GuideRolloutIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M12 3v18M3 12h18" />
    </svg>
  );
}

export function GuideMonitorIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M4 16l4-5 4 3 8-8" />
      <circle cx="20" cy="6" r="1.5" />
    </svg>
  );
}

export function FlagGlyphIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M5 3h2.8v18H5zM7.8 4h11l-2.2 4 2.2 4h-11z" />
    </svg>
  );
}

export function OrnamentStarIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M12 2l2.8 6.2L21 10l-5 4.3 1.5 6.5L12 17.6 6.5 20.8 8 14.3 3 10l6.2-1.8L12 2z" />
    </svg>
  );
}

export function OrnamentBarsIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M4 6h9v3H4zM4 11h16v3H4zM4 16h12v3H4z" />
    </svg>
  );
}

export function OrnamentCircleIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <circle cx="12" cy="12" r="5" />
    </svg>
  );
}

export function OrnamentDiamondIcon(props: IconProps) {
  return (
    <svg viewBox="0 0 24 24" {...props}>
      <path d="M12 2l1.8 5.2L19 9l-5.2 1.8L12 16l-1.8-5.2L5 9l5.2-1.8L12 2z" />
    </svg>
  );
}
