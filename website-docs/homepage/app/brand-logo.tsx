import Image from "next/image";
import { homeAssets } from "../../shared/header";

export function BrandLogo({ priority = false }: { priority?: boolean }) {
  return <span className="wk-logo"><Image src={`${homeAssets}/brand/knowledge-one.png`} alt="Hermon Knowledge One" width={904} height={208} priority={priority} /></span>;
}
