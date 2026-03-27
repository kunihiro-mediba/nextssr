"use client";

import { Swiper, SwiperSlide } from "swiper/react";

import "swiper/css";

import type { Banner } from "#types/banner.ts";

interface Props {
    banners: Banner[];
}

export function Banner({ banners }: Props) {
    return (
        <Swiper>
            {banners.map((banner, index) => (
                <SwiperSlide key={index}>
                    <a href={banner.url}>
                        <img src={banner.image} alt={banner.alt} />
                    </a>
                </SwiperSlide>
            ))}
        </Swiper>
    );
}
