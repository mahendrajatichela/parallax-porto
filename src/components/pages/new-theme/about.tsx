"use client";

import Image from "next/image";
import { motion } from "framer-motion";
import { useLanguage } from "@/src/context/language-context";
import { photo2 } from "@/src/photos";
import { SectionHeading } from "./section-heading";

export function About() {
  const { t } = useLanguage();

  return (
    <section id="about" className="bg-background py-24 md:py-32 border-t border-border">
      <div className="mx-auto max-w-[1400px] px-4 sm:px-8">
        <SectionHeading index="02" label={t.nav.about} title={t.about.title} />

        <div className="mt-12 md:mt-16 grid gap-10 md:gap-16 md:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]">
          {/* Photo */}
          <motion.figure
            initial={{ opacity: 0, y: 20 }}
            whileInView={{ opacity: 1, y: 0 }}
            viewport={{ once: true, amount: 0.3 }}
            transition={{ duration: 0.6 }}
            className="relative border border-foreground/30 bg-grid p-6 md:p-8"
          >
            <span className="absolute left-3 top-3 h-6 w-6 border-l border-t border-foreground/50" />
            <span className="absolute right-3 top-3 h-6 w-6 border-r border-t border-foreground/50" />
            <span className="absolute bottom-3 left-3 h-6 w-6 border-b border-l border-foreground/50" />
            <span className="absolute bottom-3 right-3 h-6 w-6 border-b border-r border-foreground/50" />

            <div className="group overflow-hidden">
              <Image
                src={photo2}
                alt="Chela Mahendrajati"
                placeholder="blur"
                sizes="(min-width: 768px) 40vw, 100vw"
                className="aspect-[4/5] w-full object-cover grayscale sepia-[.25] contrast-110 mix-blend-multiply dark:mix-blend-normal transition-all duration-500 group-hover:grayscale-0 group-hover:sepia-0"
              />
            </div>
            <figcaption className="mt-4 flex justify-between font-mono text-[11px] uppercase tracking-widest text-muted-foreground">
              <span>Chela Mahendrajati</span>
              <span>{t.landing.role}</span>
            </figcaption>
          </motion.figure>

          {/* Text */}
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            whileInView={{ opacity: 1, y: 0 }}
            viewport={{ once: true, amount: 0.3 }}
            transition={{ duration: 0.6, delay: 0.1 }}
            className="flex flex-col"
          >
            <p className="font-display text-3xl md:text-5xl font-bold leading-[1.05] tracking-[-0.02em] text-foreground">
              {t.about.lead}
            </p>
            <p className="mt-8 font-mono text-base md:text-lg leading-relaxed text-muted-foreground whitespace-pre-line">
              {t.about.bio}
            </p>

            <ul className="mt-8 flex flex-wrap gap-2">
              {t.about.traits.map((trait) => (
                <li
                  key={trait}
                  className="border border-primary/50 px-3 py-1.5 font-mono text-xs uppercase tracking-widest text-primary"
                >
                  {trait}
                </li>
              ))}
            </ul>

            {/* Stats */}
            <div className="mt-auto pt-12">
            <dl className="grid grid-cols-1 sm:grid-cols-3 border-t border-l border-foreground/30">
              {t.about.stats.map((stat) => (
                <div key={stat.label} className="flex flex-col-reverse justify-end border-b border-r border-foreground/30 p-5">
                  <dt className="mt-2 font-mono text-xs uppercase tracking-widest text-muted-foreground">
                    {stat.label}
                  </dt>
                  <dd className="font-display text-4xl md:text-5xl font-bold tracking-tight text-primary">
                    {stat.value}
                  </dd>
                </div>
              ))}
            </dl>
            </div>
          </motion.div>
        </div>
      </div>
    </section>
  );
}
