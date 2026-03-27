import { notFound } from "next/navigation";

import { getInformation } from "#actions/information.ts";

interface Params {
    id: string;
}

export default async function Page({ params }: { params: Promise<Params> }) {
    const { id } = await params;

    const information = await getInformation(id);

    if (!information) {
        return notFound();
    }

    return (
        <>
            <h1>{information.title}</h1>
            <p>{information.body}</p>
        </>
    );
}
