import { getBanners } from "#actions/banner.ts";
import { getInformationList } from "#actions/information.ts";
import { getServerTime } from "#actions/time.ts";
import { getUser } from "#actions/user.ts";

import { Banner } from "#components/banner.tsx";

export default async function Page() {
    const user = await getUser();

    const [now, informationList, banners] = await Promise.all([
        getServerTime(),
        getInformationList(),
        getBanners(),
    ]);

    return (
        <>
            <div>Hello, {user?.name ?? "ゲスト"}!</div>
            <div>現在のサーバー時間: {now ?? "取得できませんでした"}</div>
            {informationList && (
                <ul>
                    {informationList.map((info) => (
                        <li key={info.id}>
                            <a href={`/information/${info.id}/`}>{info.title}</a>
                        </li>
                    ))}
                </ul>
            )}
            {banners && <Banner banners={banners} />}
        </>
    );
}
